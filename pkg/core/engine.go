package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/AryaveerJ/medialens/pkg/logger"
	"github.com/AryaveerJ/medialens/pkg/models"
	"github.com/AryaveerJ/medialens/pkg/parser"
	"github.com/AryaveerJ/medialens/pkg/mediainfo"
	"go.uber.org/zap"
)

// Engine is the main analysis engine
type Engine struct {
	parser      parser.Parser
	modules     []AnalysisModule
	config      EngineConfig
}

// EngineConfig holds engine configuration
type EngineConfig struct {
	WorkerCount int
	Timeout     time.Duration
}

// NewEngine creates a new analysis engine
func NewEngine() *Engine {
	return &Engine{
		config: EngineConfig{
			WorkerCount: 16,
			Timeout:     30 * time.Minute,
		},
	}
}

// SetParser sets the playlist parser
func (e *Engine) SetParser(p parser.Parser) {
	e.parser = p
}

// EnableModule enables a module by name
func (e *Engine) EnableModule(name string) error {
	logger.Debug("enabling module", zap.String("module", name))

	module, err := GetModule(name)
	if err != nil {
		logger.Error("module not found", zap.String("module", name), zap.Error(err))
		return err
	}

	config := ModuleConfig{
		Enabled:     true,
		WorkerCount: e.config.WorkerCount,
		Options:     make(map[string]interface{}),
	}

	if err := module.Initialize(config); err != nil {
		logger.Error("failed to initialize module",
			zap.String("module", name),
			zap.Error(err),
		)
		return fmt.Errorf("failed to initialize module %s: %w", name, err)
	}

	e.modules = append(e.modules, module)
	logger.Info("module enabled", zap.String("module", name))
	return nil
}

// Analyze analyzes an HLS stream
func (e *Engine) Analyze(ctx context.Context, playlistURL string) (*models.Report, error) {
	startTime := time.Now()

	logger.Info("starting analysis",
		zap.String("url", playlistURL),
		zap.Int("modules", len(e.modules)),
	)

	// Detect format and create parser if not set
	if e.parser == nil {
		logger.Debug("detecting playlist format", zap.String("url", playlistURL))
		p, err := parser.NewParserFromURL(playlistURL)
		if err != nil {
			logger.Error("failed to create parser", zap.Error(err))
			return nil, fmt.Errorf("failed to create parser: %w", err)
		}
		e.parser = p
	}

	// Parse master playlist
	logger.Info("parsing master playlist", zap.String("url", playlistURL))
	master, err := e.parser.ParseMaster(playlistURL)
	if err != nil {
		logger.Error("failed to parse master playlist", zap.Error(err))
		return nil, fmt.Errorf("failed to parse master playlist: %w", err)
	}

	logger.Info("master playlist parsed",
		zap.Int("variants", len(master.Variants)),
	)

	// Collect tools used information
	toolsUsed := make([]models.ToolInfo, 0)
	for _, module := range e.modules {
		if module.Name() == "caption_analyzer" {
			// Get MediaInfo information from caption analyzer module
			// Import caption module to use type assertion
			if captionModule, ok := module.(interface {
				GetMediaInfoClient() *mediainfo.Client
			}); ok {
				mediaInfoClient := captionModule.GetMediaInfoClient()
				if mediaInfoClient != nil {
					path := mediaInfoClient.GetBinaryPath()
					version := "unknown"
					if versionStr, err := mediaInfoClient.GetVersion(); err == nil {
						version = versionStr
					} else {
						logger.Warn("failed to get mediainfo version", zap.Error(err))
					}
					toolsUsed = append(toolsUsed, models.ToolInfo{
						Name:    "mediainfo",
						Version: version,
						Path:    path,
					})
				}
			}
		}
	}

	// Create report
	report := &models.Report{
		AnalysisMetadata: models.AnalysisMetadata{
			ToolName:          "medialens",
			ToolVersion:        "1.0.0",
			AnalysisTimestamp: time.Now(),
			Config: models.Config{
				WorkerCount:   e.config.WorkerCount,
				Timeout:       e.config.Timeout.String(),
				EnabledModules: getModuleNames(e.modules),
			},
			ToolsUsed: toolsUsed,
		},
		Input: models.Input{
			URL:            playlistURL,
			Type:           "HLS_VOD",
			DetectedFormat: "HLS",
		},
		Variants: make([]models.VariantReport, 0, len(master.Variants)),
	}

	// Build a map of groupID -> closed caption alternatives from master manifest
	ccGroupMap := make(map[string][]models.ClosedCaptionAlternative)
	for _, group := range master.ClosedCaptionGroups {
		ccGroupMap[group.GroupID] = group.Captions
	}

	// Create orchestrator
	orchestrator := NewOrchestrator(e.modules)

	// Analyze each variant
	for _, variant := range master.Variants {
		logger.Info("analyzing variant",
			zap.String("variant_id", variant.VariantID),
			zap.String("playlist_url", variant.PlaylistURL),
		)

		// Parse media playlist
		media, err := e.parser.ParseMedia(variant.PlaylistURL)
		if err != nil {
			logger.Warn("failed to parse media playlist",
				zap.String("variant_id", variant.VariantID),
				zap.Error(err),
			)
			continue // Skip variants that fail to parse
		}

		logger.Debug("media playlist parsed",
			zap.String("variant_id", variant.VariantID),
			zap.Int("segments", len(media.Segments)),
		)

		// Analyze variant
		moduleReports, err := orchestrator.AnalyzeVariant(ctx, &variant, media.Segments)
		if err != nil {
			logger.Error("variant analysis failed",
				zap.String("variant_id", variant.VariantID),
				zap.Error(err),
			)
			continue // Skip variants that fail analysis
		}

		logger.Info("variant analysis complete",
			zap.String("variant_id", variant.VariantID),
			zap.Int("modules", len(moduleReports)),
		)

		// Calculate variant duration
		durationSec := 0.0
		for _, seg := range media.Segments {
			durationSec += seg.Duration
		}

		variantReport := models.VariantReport{
			VariantID:            variant.VariantID,
			Bandwidth:            variant.Bandwidth,
			Resolution:           variant.Resolution,
			Codecs:               variant.Codecs,
			PlaylistURL:          variant.PlaylistURL,
			DurationSec:          durationSec,
			SegmentCount:         len(media.Segments),
			ClosedCaptionGroupID: variant.ClosedCaptionGroupID,
			ClosedCaptionInfo:    variant.ClosedCaptionInfo,
			AnalysisResults:      make(map[string]interface{}),
		}

		// Extract closed caption info from caption analyzer results and match with master manifest
		// Initialize closed_caption_info container
		variantReport.ClosedCaptionInfo = &models.ClosedCaptionInfoContainer{
			Master:   make([]models.ClosedCaptionInfo, 0),
			Segments: make([]models.ClosedCaptionInfo, 0),
		}
		
		// Get closed caption alternatives from master manifest for this variant's group
		ccAlternatives := ccGroupMap[variant.ClosedCaptionGroupID]
		
		// Populate master array with all alternatives from master manifest for this variant's group
		// The ccGroupMap already contains deduplicated entries per group ID from parsing
		if len(ccAlternatives) > 0 {
			logger.Debug("populating closed caption info from master",
				zap.String("variant_id", variant.VariantID),
				zap.String("group_id", variant.ClosedCaptionGroupID),
				zap.Int("alternatives_count", len(ccAlternatives)),
			)
			for _, alt := range ccAlternatives {
				variantReport.ClosedCaptionInfo.Master = append(variantReport.ClosedCaptionInfo.Master, models.ClosedCaptionInfo{
					InstreamID: alt.InstreamID,
					Language:   alt.Language,
					Name:       alt.Name,
					Format:     "", // Format is detected from segments, not in master manifest
				})
			}
		}
		
		// Populate segments array with detected captions if caption analyzer results are available
		if moduleReport, ok := moduleReports["caption_analyzer"]; ok {
			groupID := variant.ClosedCaptionGroupID
			
			// Try to work with the struct directly to preserve field order
			// First, marshal to get a temporary map for modification
			jsonBytes, err := json.Marshal(moduleReport.Data)
			if err == nil {
				var aggResult map[string]interface{}
				if err := json.Unmarshal(jsonBytes, &aggResult); err == nil {
					// Add group_id to caption_availability entries
					if capAvail, ok := aggResult["caption_availability"].([]interface{}); ok {
						for _, item := range capAvail {
							if itemMap, ok := item.(map[string]interface{}); ok {
								// Add group_id to each caption_availability entry
								if groupID != "" {
									itemMap["group_id"] = groupID
								}
							}
						}
					}
					
					// Extract caption_availability for populating segments
					var captionAvail []interface{}
					if capAvail, ok := aggResult["caption_availability"].([]interface{}); ok {
						captionAvail = capAvail
					}
					
					if len(captionAvail) > 0 {
						// Populate segments array with all detected captions
						for _, item := range captionAvail {
							if itemMap, ok := item.(map[string]interface{}); ok {
								detectedInstreamID := ""
								detectedLanguage := ""
								detectedFormat := ""
								
								if instreamID, ok := itemMap["instream_id"].(string); ok {
									detectedInstreamID = instreamID
								}
								if lang, ok := itemMap["language"].(string); ok {
									detectedLanguage = lang
								}
								if format, ok := itemMap["format"].(string); ok {
									detectedFormat = format
								}
								
								if detectedInstreamID != "" {
									// Add to detected segments list
									variantReport.ClosedCaptionInfo.Segments = append(variantReport.ClosedCaptionInfo.Segments, models.ClosedCaptionInfo{
										InstreamID: detectedInstreamID,
										Language:   detectedLanguage,
										Format:     detectedFormat,
									})
								}
							}
						}
					}
					
					// Reconstruct the map with correct field order
					// Always set all fields in the desired order to ensure consistent JSON output
					orderedResult := make(map[string]interface{})
					orderedResult["total_segments"] = aggResult["total_segments"]
					orderedResult["segments_analyzed"] = aggResult["segments_analyzed"]
					orderedResult["present"] = aggResult["present"]
					orderedResult["absent"] = aggResult["absent"]
					orderedResult["errors"] = aggResult["errors"]
					orderedResult["caption_availability"] = aggResult["caption_availability"]
					
					// Update module report data with ordered map
					moduleReport.Data = orderedResult
					moduleReports["caption_analyzer"] = moduleReport
				}
			}
		}

		// Add module reports
		for moduleName, moduleReport := range moduleReports {
			variantReport.AnalysisResults[moduleName] = moduleReport
		}

		report.Variants = append(report.Variants, variantReport)
	}

	// Generate summary
	report.Summary = models.Summary{
		TotalVariants:   len(report.Variants),
		ModulesExecuted: len(e.modules),
		ModulesSucceeded: len(e.modules), // Simplified for now
		ModulesFailed:    0,
		OverallStatus:    "success",
		KeyFindings:      generateKeyFindings(report, master),
	}

	report.AnalysisMetadata.ProcessingTimeMs = time.Since(startTime).Milliseconds()

	logger.Info("analysis complete",
		zap.Int("variants", len(report.Variants)),
		zap.Int64("processing_time_ms", report.AnalysisMetadata.ProcessingTimeMs),
	)

	return report, nil
}

func getModuleNames(modules []AnalysisModule) []string {
	names := make([]string, len(modules))
	for i, m := range modules {
		names[i] = m.Name()
	}
	return names
}

func generateKeyFindings(report *models.Report, master *models.MasterPlaylist) []map[string]interface{} {
	findings := make([]map[string]interface{}, 0)
	
	// Track per closed caption group, per language/instream_id
	// Structure: groupID -> language+instreamID -> variants by availability
	type VariantAvailability struct {
		VariantID    string  `json:"variant_id"`
		PlaylistURL  string  `json:"playlist_url"`
		Availability float64 `json:"availability"`
	}
	
	type LangInstreamKey struct {
		Language   string
		InstreamID string
		Name       string
	}
	
	// Map: groupID -> langInstreamKey -> availability buckets
	groupData := make(map[string]map[LangInstreamKey]struct {
		Above50 []VariantAvailability
		Below50 []VariantAvailability
		Zero    []VariantAvailability
	})
	
	// Build a map of groupID -> closed caption alternatives from master manifest
	ccGroupMap := make(map[string][]models.ClosedCaptionAlternative)
	for _, group := range master.ClosedCaptionGroups {
		ccGroupMap[group.GroupID] = group.Captions
		// Initialize group data structure for all alternatives from master manifest
		// This ensures all languages are included even if not detected
		if groupData[group.GroupID] == nil {
			groupData[group.GroupID] = make(map[LangInstreamKey]struct {
				Above50 []VariantAvailability
				Below50 []VariantAvailability
				Zero    []VariantAvailability
			})
		}
		// Pre-populate with all alternatives from master manifest
		for _, alt := range group.Captions {
			key := LangInstreamKey{
				Language:   alt.Language,
				InstreamID: alt.InstreamID,
				Name:       alt.Name,
			}
			if groupData[group.GroupID][key].Above50 == nil {
				groupData[group.GroupID][key] = struct {
					Above50 []VariantAvailability
					Below50 []VariantAvailability
					Zero    []VariantAvailability
				}{
					Above50: make([]VariantAvailability, 0),
					Below50: make([]VariantAvailability, 0),
					Zero:    make([]VariantAvailability, 0),
				}
			}
		}
	}
	
	// Process each variant
	for _, variant := range report.Variants {
		if captionReportRaw, ok := variant.AnalysisResults["caption_analyzer"]; ok {
			// Extract data from module report
			var data map[string]interface{}
			
			// Handle both ModuleReport struct and JSON-unmarshaled map
			if moduleReport, ok := captionReportRaw.(ModuleReport); ok {
				if moduleReport.Data != nil {
					jsonBytes, err := json.Marshal(moduleReport.Data)
					if err == nil {
						if err := json.Unmarshal(jsonBytes, &data); err != nil {
							logger.Error("failed to unmarshal module report data", zap.Error(err))
							continue
						}
					}
				}
			} else if captionData, ok := captionReportRaw.(map[string]interface{}); ok {
				// Handle JSON-unmarshaled map structure
				if dataField, ok := captionData["data"].(map[string]interface{}); ok {
					data = dataField
				} else {
					// Data might be at top level
					data = captionData
				}
			}
			
			if data == nil {
				continue
			}
			
			// Get closed caption group ID (use "default" if not specified)
			groupID := variant.ClosedCaptionGroupID
			if groupID == "" {
				groupID = "default"
			}
			
			// Get closed caption alternatives from master manifest for this group
			ccAlternatives := ccGroupMap[groupID]
			
			// Initialize group if needed
			if groupData[groupID] == nil {
				groupData[groupID] = make(map[LangInstreamKey]struct {
					Above50 []VariantAvailability
					Below50 []VariantAvailability
					Zero    []VariantAvailability
				})
			}
			
			// Extract caption_availability from detected captions
			var captionAvail []interface{}
			if capAvail, ok := data["caption_availability"].([]interface{}); ok {
				captionAvail = capAvail
			}
			
			if len(captionAvail) > 0 {
				// Match detected captions with master manifest alternatives
				for _, item := range captionAvail {
					if itemMap, ok := item.(map[string]interface{}); ok {
						detectedLanguage := ""
						detectedInstreamID := ""
						availabilityPct := 0.0
						
						if lang, ok := itemMap["language"].(string); ok {
							detectedLanguage = lang
						}
						if instream, ok := itemMap["instream_id"].(string); ok {
							detectedInstreamID = instream
						}
						if avail, ok := itemMap["availability_percentage"].(float64); ok {
							availabilityPct = avail
						}
						
						// Match with master manifest closed caption alternative
						// Prioritize instream_id matching (most reliable)
						var matchedAlt *models.ClosedCaptionAlternative
						
						// First try: match by instream_id (exact match)
						if detectedInstreamID != "" {
							for i := range ccAlternatives {
								alt := &ccAlternatives[i]
								if alt.InstreamID == detectedInstreamID {
									matchedAlt = alt
									break
								}
							}
						}
						
						// Second try: match by language if instream_id didn't match
						if matchedAlt == nil && detectedLanguage != "" {
							for i := range ccAlternatives {
								alt := &ccAlternatives[i]
								if strings.EqualFold(alt.Language, detectedLanguage) {
									matchedAlt = alt
									break
								}
							}
						}
						
						// Third try: if MediaInfo detected CC2 but master has CC3, 
						// try to match by position/index (CC1->CC1, CC2->CC3, etc.)
						if matchedAlt == nil && detectedInstreamID != "" && len(ccAlternatives) > 0 {
							// Extract number from detected instream_id (e.g., "CC2" -> 2)
							detectedNum := extractInstreamNumber(detectedInstreamID)
							if detectedNum > 0 && detectedNum <= len(ccAlternatives) {
								// Match by index (CC1=index 0, CC2=index 1, etc.)
								matchedAlt = &ccAlternatives[detectedNum-1]
							}
						}
						
						// Last resort: use first alternative if still no match
						if matchedAlt == nil && len(ccAlternatives) > 0 {
							matchedAlt = &ccAlternatives[0]
						}
						
						if matchedAlt == nil {
							continue
						}
						
						// Use master manifest data: language, name, instream_id
						key := LangInstreamKey{
							Language:   matchedAlt.Language,
							InstreamID: matchedAlt.InstreamID,
							Name:       matchedAlt.Name,
						}
						
						if groupData[groupID][key].Above50 == nil {
							groupData[groupID][key] = struct {
								Above50 []VariantAvailability
								Below50 []VariantAvailability
								Zero    []VariantAvailability
							}{
								Above50: make([]VariantAvailability, 0),
								Below50: make([]VariantAvailability, 0),
								Zero:    make([]VariantAvailability, 0),
							}
						}
						
					// Check if this variant is already added for this key
					// Use both VariantID and PlaylistURL to uniquely identify variants
					entry := groupData[groupID][key]
					variantExists := false
					for _, v := range entry.Above50 {
						if v.VariantID == variant.VariantID && v.PlaylistURL == variant.PlaylistURL {
							variantExists = true
							break
						}
					}
					if !variantExists {
						for _, v := range entry.Below50 {
							if v.VariantID == variant.VariantID && v.PlaylistURL == variant.PlaylistURL {
								variantExists = true
								break
							}
						}
					}
					if !variantExists {
						for _, v := range entry.Zero {
							if v.VariantID == variant.VariantID && v.PlaylistURL == variant.PlaylistURL {
								variantExists = true
								break
							}
						}
					}
					
					if !variantExists {
						variantAvail := VariantAvailability{
							VariantID:    variant.VariantID,
							PlaylistURL:  variant.PlaylistURL,
							Availability: availabilityPct,
						}
						
						if availabilityPct > 50 {
							entry.Above50 = append(entry.Above50, variantAvail)
						} else if availabilityPct > 0 {
							entry.Below50 = append(entry.Below50, variantAvail)
						} else {
							entry.Zero = append(entry.Zero, variantAvail)
						}
						groupData[groupID][key] = entry
					}
					}
				}
			} else {
				// Fallback: use overall availability and master manifest alternatives
				var overallAvailability float64 = 0
				if avail, ok := data["availability_percentage"].(float64); ok {
					overallAvailability = avail
				}
				
				// Use master manifest closed caption alternatives
				for _, alt := range ccAlternatives {
					key := LangInstreamKey{
						Language:   alt.Language,
						InstreamID: alt.InstreamID,
						Name:       alt.Name,
					}
					
					if groupData[groupID][key].Above50 == nil {
						groupData[groupID][key] = struct {
							Above50 []VariantAvailability
							Below50 []VariantAvailability
							Zero    []VariantAvailability
						}{
							Above50: make([]VariantAvailability, 0),
							Below50: make([]VariantAvailability, 0),
							Zero:    make([]VariantAvailability, 0),
						}
					}
					
					// Check if this variant is already added for this key
					// Use both VariantID and PlaylistURL to uniquely identify variants
					entry := groupData[groupID][key]
					variantExists := false
					for _, v := range entry.Above50 {
						if v.VariantID == variant.VariantID && v.PlaylistURL == variant.PlaylistURL {
							variantExists = true
							break
						}
					}
					if !variantExists {
						for _, v := range entry.Below50 {
							if v.VariantID == variant.VariantID && v.PlaylistURL == variant.PlaylistURL {
								variantExists = true
								break
							}
						}
					}
					if !variantExists {
						for _, v := range entry.Zero {
							if v.VariantID == variant.VariantID && v.PlaylistURL == variant.PlaylistURL {
								variantExists = true
								break
							}
						}
					}
					
					if !variantExists {
						variantAvail := VariantAvailability{
							VariantID:    variant.VariantID,
							PlaylistURL:  variant.PlaylistURL,
							Availability: overallAvailability,
						}
						
						if overallAvailability > 50 {
							entry.Above50 = append(entry.Above50, variantAvail)
						} else if overallAvailability > 0 {
							entry.Below50 = append(entry.Below50, variantAvail)
						} else {
							entry.Zero = append(entry.Zero, variantAvail)
						}
						groupData[groupID][key] = entry
					}
				}
			}
		}
	}
	
	// Build the findings structure
	if len(groupData) > 0 {
		captionAnalyzerGroups := make(map[string]interface{})
		
		for groupID, langInstreamData := range groupData {
			langInstreamList := make([]map[string]interface{}, 0)
			
			for key, availData := range langInstreamData {
				langInstreamEntry := map[string]interface{}{
					"language":    key.Language,
					"instream_id": key.InstreamID,
				}
				if key.Name != "" {
					langInstreamEntry["name"] = key.Name
				}
				
				// Convert slices to []map[string]interface{}
				above50Map := make([]map[string]interface{}, len(availData.Above50))
				for i, v := range availData.Above50 {
					above50Map[i] = map[string]interface{}{
						"variant_id":   v.VariantID,
						"playlist_url": v.PlaylistURL,
						"availability":  v.Availability,
					}
				}
				
				below50Map := make([]map[string]interface{}, len(availData.Below50))
				for i, v := range availData.Below50 {
					below50Map[i] = map[string]interface{}{
						"variant_id":   v.VariantID,
						"playlist_url": v.PlaylistURL,
						"availability":  v.Availability,
					}
				}
				
				zeroMap := make([]map[string]interface{}, len(availData.Zero))
				for i, v := range availData.Zero {
					zeroMap[i] = map[string]interface{}{
						"variant_id":   v.VariantID,
						"playlist_url": v.PlaylistURL,
						"availability":  v.Availability,
					}
				}
				
				langInstreamEntry["above_50"] = above50Map
				langInstreamEntry["below_50"] = below50Map
				langInstreamEntry["zero"] = zeroMap
				
				langInstreamList = append(langInstreamList, langInstreamEntry)
			}
			
			captionAnalyzerGroups[groupID] = map[string]interface{}{
				"caption_availability": langInstreamList,
			}
		}
		
		captionAnalyzer := map[string]interface{}{
			"caption_analyzer": captionAnalyzerGroups,
		}
		
		findings = append(findings, captionAnalyzer)
	}
	
	return findings
}

// extractInstreamNumber extracts the number from instream_id (e.g., "CC2" -> 2, "SERVICE3" -> 3)
func extractInstreamNumber(instreamID string) int {
	if instreamID == "" {
		return 0
	}
	
	// Try to extract number from CC1, CC2, etc.
	if strings.HasPrefix(strings.ToUpper(instreamID), "CC") {
		var num int
		if _, err := fmt.Sscanf(instreamID, "CC%d", &num); err == nil {
			return num
		}
	}
	
	// Try to extract number from SERVICE1, SERVICE2, etc.
	if strings.HasPrefix(strings.ToUpper(instreamID), "SERVICE") {
		var num int
		if _, err := fmt.Sscanf(instreamID, "SERVICE%d", &num); err == nil {
			return num
		}
	}
	
	return 0
}
