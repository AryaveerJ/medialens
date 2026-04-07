package caption

import (
	"context"
	"fmt"
	"os"

	"github.com/AryaveerJ/medialens/pkg/core"
	"github.com/AryaveerJ/medialens/pkg/downloader"
	"github.com/AryaveerJ/medialens/pkg/logger"
	"github.com/AryaveerJ/medialens/pkg/mediainfo"
	"github.com/AryaveerJ/medialens/pkg/models"
	"go.uber.org/zap"
)

// CaptionAnalyzerModule analyzes closed captions in video segments
type CaptionAnalyzerModule struct {
	mediaInfo  *mediainfo.Client
	downloader *downloader.Downloader
	config     core.ModuleConfig
}

// New creates a new CaptionAnalyzerModule
func New() *CaptionAnalyzerModule {
	return &CaptionAnalyzerModule{}
}

// Name returns the module identifier
func (m *CaptionAnalyzerModule) Name() string {
	return "caption_analyzer"
}

// Description returns what this module analyzes
func (m *CaptionAnalyzerModule) Description() string {
	return "Detects and validates closed captions (CEA-608/708) in video segments"
}

// Initialize prepares the module with configuration
func (m *CaptionAnalyzerModule) Initialize(config core.ModuleConfig) error {
	logger.Debug("initializing caption analyzer module")

	m.config = config

	mediaInfoPath := ""
	if path, ok := config.Options["mediainfo_path"].(string); ok {
		mediaInfoPath = path
	}

	m.mediaInfo = mediainfo.NewClient(mediaInfoPath)
	m.downloader = downloader.NewDownloader()

	logger.Info("caption analyzer module initialized",
		zap.String("mediainfo_path", mediaInfoPath),
	)

	return nil
}

// GetMediaInfoClient returns the MediaInfo client instance (for tool info collection)
func (m *CaptionAnalyzerModule) GetMediaInfoClient() *mediainfo.Client {
	return m.mediaInfo
}

// AnalyzeSegment processes a single segment
func (m *CaptionAnalyzerModule) AnalyzeSegment(ctx context.Context, segment *models.Segment) (interface{}, error) {
	result := &SegmentResult{
		MSQ:        segment.MSQ,
		SegmentURL: segment.URL,
		Duration:   segment.Duration,
	}

	logger.Debug("analyzing segment",
		zap.Uint64("msq", segment.MSQ),
		zap.String("url", segment.URL),
	)

	// Download segment to temp file
	tempFile, err := m.downloader.DownloadToTemp(segment.URL)
	if err != nil {
		logger.Warn("failed to download segment",
			zap.Uint64("msq", segment.MSQ),
			zap.Error(err),
		)
		result.Error = err.Error()
		return result, nil
	}
	defer os.Remove(tempFile)

	// Analyze with MediaInfo
	mediaInfoResult, err := m.mediaInfo.Analyze(tempFile)
	if err != nil {
		logger.Warn("mediainfo analysis failed",
			zap.Uint64("msq", segment.MSQ),
			zap.Error(err),
		)
		result.Error = err.Error()
		return result, nil
	}

	// Check for closed captions
	result.CCDetected = mediaInfoResult.HasClosedCaptions()
	if result.CCDetected {
		result.CaptionInfo = mediaInfoResult.GetCaptionInfo()
		logger.Debug("closed captions detected",
			zap.Uint64("msq", segment.MSQ),
			zap.Int("caption_count", len(result.CaptionInfo)),
		)
	} else {
		logger.Debug("no closed captions detected", zap.Uint64("msq", segment.MSQ))
	}

	return result, nil
}

// AggregateResults combines results from all segments
func (m *CaptionAnalyzerModule) AggregateResults(results []interface{}) (interface{}, error) {
	aggregated := &AggregatedResult{
		TotalSegments:    len(results),
		SegmentsAnalyzed: len(results),
		PresentSegments:  make([]SegmentResult, 0),
		AbsentSegments:   make([]SegmentResult, 0),
		ErrorSegments:    make([]SegmentResult, 0),
	}

	// Track per-language/instream_id availability
	type langInstreamKey struct {
		Language   string
		InstreamID string
		Format     string
	}
	langInstreamCounts := make(map[langInstreamKey]struct {
		Present int
		Absent  int
		Total   int
	})

	// First pass: collect all unique language/instream_id combinations
	allKeys := make(map[langInstreamKey]bool)
	for _, r := range results {
		result, ok := r.(*SegmentResult)
		if !ok || result.Error != "" || !result.CCDetected {
			continue
		}
		for _, ccInfo := range result.CaptionInfo {
			key := langInstreamKey{
				Language:   ccInfo.Language,
				InstreamID: ccInfo.InstreamID,
				Format:     ccInfo.Format,
			}
			allKeys[key] = true
		}
	}

	// Initialize counts for all keys
	for key := range allKeys {
		langInstreamCounts[key] = struct {
			Present int
			Absent  int
			Total   int
		}{Present: 0, Absent: 0, Total: 0}
	}

	// Second pass: count present/absent for each language/instream_id combination
	for _, r := range results {
		result, ok := r.(*SegmentResult)
		if !ok {
			continue
		}

		if result.Error != "" {
			aggregated.ErrorSegments = append(aggregated.ErrorSegments, *result)
			continue
		}

		if result.CCDetected {
			aggregated.PresentSegments = append(aggregated.PresentSegments, *result)

			// For each known language/instream_id combination, check if it's present in this segment
			for key := range allKeys {
				counts := langInstreamCounts[key]
				counts.Total++
				
				found := false
				for _, ccInfo := range result.CaptionInfo {
					if ccInfo.Language == key.Language && ccInfo.InstreamID == key.InstreamID {
						found = true
						break
					}
				}
				
				if found {
					counts.Present++
				} else {
					counts.Absent++
				}
				langInstreamCounts[key] = counts
			}
		} else {
			aggregated.AbsentSegments = append(aggregated.AbsentSegments, *result)
			
			// No captions at all, count as absent for all language/instream_id combinations
			for key := range allKeys {
				counts := langInstreamCounts[key]
				counts.Total++
				counts.Absent++
				langInstreamCounts[key] = counts
			}
		}
	}

	// Convert map to slice for caption_availability only
	aggregated.CaptionAvailability = make([]CaptionAvailability, 0, len(langInstreamCounts))
	for key, counts := range langInstreamCounts {
		availabilityPct := float64(0)
		if counts.Total > 0 {
			availabilityPct = float64(counts.Present) / float64(counts.Total) * 100
		}
		
		// Populate caption_availability
		aggregated.CaptionAvailability = append(aggregated.CaptionAvailability, CaptionAvailability{
			InstreamID:      key.InstreamID,
			Language:        key.Language,
			Format:          key.Format,
			PresentCount:    counts.Present,
			AbsentCount:     counts.Absent,
			TotalSegments:   counts.Total,
			AvailabilityPct: availabilityPct,
		})
	}

	logger.Info("caption analysis aggregation complete",
		zap.Int("total_segments", aggregated.TotalSegments),
		zap.Int("segments_analyzed", aggregated.SegmentsAnalyzed),
		zap.Int("error_count", len(aggregated.ErrorSegments)),
		zap.Int("caption_availability_combinations", len(aggregated.CaptionAvailability)),
		zap.Int("present_segments", len(aggregated.PresentSegments)),
		zap.Int("absent_segments", len(aggregated.AbsentSegments)),
	)

	return aggregated, nil
}

// GenerateReport produces the final output for this module
func (m *CaptionAnalyzerModule) GenerateReport(aggregated interface{}) (core.ModuleReport, error) {
	agg, ok := aggregated.(*AggregatedResult)
	if !ok {
		return core.ModuleReport{}, fmt.Errorf("invalid aggregated result type")
	}

	return core.ModuleReport{
		ModuleName:       m.Name(),
		ModuleVersion:    "1.0.0",
		Status:           "completed",
		ProcessingTimeMs: 0, // Will be set by orchestrator
		Data:             agg,
	}, nil
}

// Cleanup releases resources
func (m *CaptionAnalyzerModule) Cleanup() error {
	return nil
}

// Register the module
func init() {
	core.RegisterModule("caption_analyzer", func() core.AnalysisModule {
		return New()
	})
}
