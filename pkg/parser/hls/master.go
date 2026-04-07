package hls

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/AryaveerJ/medialens/pkg/logger"
	"github.com/AryaveerJ/medialens/pkg/models"
	"github.com/grafov/m3u8"
	"go.uber.org/zap"
)

// ParseMaster parses an HLS master playlist
func (p *HLSParser) ParseMaster(playlistURL string) (*models.MasterPlaylist, error) {
	logger.Debug("fetching master playlist", zap.String("url", playlistURL))

	resp, err := http.Get(playlistURL)
	if err != nil {
		logger.Error("failed to fetch master playlist", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch master playlist: %w", err)
	}
	defer resp.Body.Close()

	// Read the raw playlist content to parse INSTREAM-ID manually
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("failed to read master playlist", zap.Error(err))
		return nil, fmt.Errorf("failed to read master playlist: %w", err)
	}

	// Create a new reader from the bytes for m3u8 library
	playlistReader := bytes.NewReader(bodyBytes)

	logger.Debug("decoding master playlist", zap.String("url", playlistURL))
	playlist, _, err := m3u8.DecodeFrom(playlistReader, true)
	if err != nil {
		logger.Error("failed to decode master playlist", zap.Error(err))
		return nil, fmt.Errorf("failed to decode master playlist: %w", err)
	}

	// Parse INSTREAM-ID from raw content
	instreamIDMap := parseInstreamIDFromRawPlaylist(string(bodyBytes))

	masterPlaylist, ok := playlist.(*m3u8.MasterPlaylist)
	if !ok {
		logger.Error("not a master playlist", zap.String("url", playlistURL))
		return nil, fmt.Errorf("not a master playlist")
	}

	logger.Info("master playlist parsed",
		zap.String("url", playlistURL),
		zap.Int("variants", len(masterPlaylist.Variants)),
	)

	result := &models.MasterPlaylist{
		URL:      playlistURL,
		Variants: make([]models.Variant, 0, len(masterPlaylist.Variants)),
	}

	baseURL, err := url.Parse(playlistURL)
	if err != nil {
		return nil, fmt.Errorf("invalid playlist URL: %w", err)
	}

	// Extract closed caption groups from EXT-X-MEDIA tags
	// NOTE: grafov/m3u8 library stores EXT-X-MEDIA tags in variant.Alternatives for EACH variant
	// So if multiple variants reference the same closed caption group, the same EXT-X-MEDIA tag
	// appears in variant.Alternatives for each of those variants, requiring deduplication
	ccGroupsMap := make(map[string]*models.ClosedCaptionGroup)
	for _, variant := range masterPlaylist.Variants {
		logger.Debug("processing variant for CC groups",
			zap.String("variant_uri", variant.URI),
			zap.Int("alternatives_count", len(variant.Alternatives)),
		)
		for _, alt := range variant.Alternatives {
			if alt.Type == "CLOSED-CAPTIONS" {
				groupID := alt.GroupId
				if groupID == "" {
					continue
				}

				if _, exists := ccGroupsMap[groupID]; !exists {
					ccGroupsMap[groupID] = &models.ClosedCaptionGroup{
						GroupID:  groupID,
						Captions: make([]models.ClosedCaptionAlternative, 0),
					}
				}

				// Parse autoselect (can be "YES" or "NO")
				autoselect := false
				if strings.ToUpper(alt.Autoselect) == "YES" {
					autoselect = true
				}

				// Try to get INSTREAM-ID from the map we parsed from raw content
				// Key format: groupID:language:name
				instreamID := ""
				key := fmt.Sprintf("%s:%s:%s", groupID, alt.Language, alt.Name)
				if id, ok := instreamIDMap[key]; ok {
					instreamID = id
				} else {
					// Fallback: try with just groupID:language
					key2 := fmt.Sprintf("%s:%s", groupID, alt.Language)
					if id, ok := instreamIDMap[key2]; ok {
						instreamID = id
					} else if alt.Subtitles != "" {
						// Last resort: use Subtitles field (might contain INSTREAM-ID)
						instreamID = alt.Subtitles
					}
				}

				// Check if this entry already exists in the group (deduplicate)
				// This is needed because the m3u8 library stores EXT-X-MEDIA tags per variant,
				// so the same tag appears multiple times when iterating through all variants
				// Use instream_id + language + name as unique key
				exists := false
				for _, existing := range ccGroupsMap[groupID].Captions {
					if existing.InstreamID == instreamID && 
					   existing.Language == alt.Language && 
					   existing.Name == alt.Name {
						exists = true
						logger.Debug("duplicate CC alternative skipped",
							zap.String("group_id", groupID),
							zap.String("instream_id", instreamID),
							zap.String("language", alt.Language),
							zap.String("name", alt.Name),
						)
						break
					}
				}

				if !exists {
					ccGroupsMap[groupID].Captions = append(ccGroupsMap[groupID].Captions, models.ClosedCaptionAlternative{
						GroupID:    groupID,
						Language:   alt.Language,
						Name:       alt.Name,
						InstreamID: instreamID,
						Default:    alt.Default,
						Autoselect: autoselect,
					})
					logger.Debug("added CC alternative to group",
						zap.String("group_id", groupID),
						zap.String("instream_id", instreamID),
						zap.String("language", alt.Language),
						zap.String("name", alt.Name),
						zap.Int("total_in_group", len(ccGroupsMap[groupID].Captions)),
					)
				}
			}
		}
	}

	// Convert map to slice
	result.ClosedCaptionGroups = make([]models.ClosedCaptionGroup, 0, len(ccGroupsMap))
	for _, group := range ccGroupsMap {
		result.ClosedCaptionGroups = append(result.ClosedCaptionGroups, *group)
	}

	logger.Info("closed caption groups extracted",
		zap.Int("groups", len(result.ClosedCaptionGroups)),
	)

	// Parse variants and link to closed caption groups
	for i, variant := range masterPlaylist.Variants {
		variantURL := resolveURL(baseURL, variant.URI)

		variantID := fmt.Sprintf("variant_%d", i)
		if variant.Resolution != "" {
			// Extract resolution for variant ID (e.g., "1920x1080" -> "variant_1080p")
			resParts := strings.Split(variant.Resolution, "x")
			if len(resParts) == 2 {
				variantID = fmt.Sprintf("variant_%sp", resParts[1])
			}
		}

		frameRate := variant.FrameRate

		// Extract closed caption group ID from CLOSED-CAPTIONS attribute
		closedCaptionGroupID := variant.Captions
		if closedCaptionGroupID == "NONE" {
			closedCaptionGroupID = ""
		}

		result.Variants = append(result.Variants, models.Variant{
			VariantID:            variantID,
			Bandwidth:            variant.Bandwidth,
			Resolution:           variant.Resolution,
			Codecs:               variant.Codecs,
			FrameRate:            frameRate,
			PlaylistURL:          variantURL,
			ClosedCaptionGroupID: closedCaptionGroupID,
		})
	}

	logger.Info("master playlist parsing complete",
		zap.Int("variants", len(result.Variants)),
		zap.Int("cc_groups", len(result.ClosedCaptionGroups)),
	)

	return result, nil
}

// resolveURL resolves a relative URL against a base URL
func resolveURL(base *url.URL, ref string) string {
	if ref == "" {
		return ""
	}

	refURL, err := url.Parse(ref)
	if err != nil {
		return ref
	}

	if refURL.IsAbs() {
		return ref
	}

	return base.ResolveReference(refURL).String()
}

// parseInstreamIDFromRawPlaylist extracts INSTREAM-ID from raw playlist content
// Returns a map with keys like "groupID:language:name" -> "INSTREAM-ID"
func parseInstreamIDFromRawPlaylist(content string) map[string]string {
	result := make(map[string]string)
	
	// Pattern to match EXT-X-MEDIA tags with CLOSED-CAPTIONS
	// Example: #EXT-X-MEDIA:TYPE=CLOSED-CAPTIONS,GROUP-ID="cc-scc-de-fr",NAME="German",DEFAULT=YES,LANGUAGE="de",INSTREAM-ID="CC1"
	pattern := regexp.MustCompile(`#EXT-X-MEDIA:TYPE=CLOSED-CAPTIONS[^\n]*`)
	matches := pattern.FindAllString(content, -1)
	
	for _, match := range matches {
		// Extract GROUP-ID
		groupIDMatch := regexp.MustCompile(`GROUP-ID="([^"]+)"`)
		groupID := ""
		if m := groupIDMatch.FindStringSubmatch(match); len(m) > 1 {
			groupID = m[1]
		}
		
		// Extract LANGUAGE
		languageMatch := regexp.MustCompile(`LANGUAGE="([^"]+)"`)
		language := ""
		if m := languageMatch.FindStringSubmatch(match); len(m) > 1 {
			language = m[1]
		}
		
		// Extract NAME
		nameMatch := regexp.MustCompile(`NAME="([^"]+)"`)
		name := ""
		if m := nameMatch.FindStringSubmatch(match); len(m) > 1 {
			name = m[1]
		}
		
		// Extract INSTREAM-ID
		instreamIDMatch := regexp.MustCompile(`INSTREAM-ID="([^"]+)"`)
		instreamID := ""
		if m := instreamIDMatch.FindStringSubmatch(match); len(m) > 1 {
			instreamID = m[1]
		}
		
		if groupID != "" && instreamID != "" {
			// Store with multiple key formats for flexible lookup
			if language != "" && name != "" {
				key := fmt.Sprintf("%s:%s:%s", groupID, language, name)
				result[key] = instreamID
			}
			if language != "" {
				key := fmt.Sprintf("%s:%s", groupID, language)
				result[key] = instreamID
			}
		}
	}
	
	return result
}
