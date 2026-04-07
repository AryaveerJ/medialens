package mediainfo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/AryaveerJ/medialens/pkg/logger"
	"go.uber.org/zap"
)

// Client wraps the MediaInfo CLI tool
type Client struct {
	binaryPath string
	timeout    time.Duration
}

// NewClient creates a new MediaInfo client
// If binaryPath is empty, it defaults to "mediainfo" (expects it in PATH)
func NewClient(binaryPath string) *Client {
	if binaryPath == "" {
		binaryPath = "mediainfo"
	}

	return &Client{
		binaryPath: binaryPath,
		timeout:    10 * time.Second,
	}
}

// SetTimeout sets the timeout for MediaInfo operations
func (c *Client) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}

// GetBinaryPath returns the MediaInfo binary path
func (c *Client) GetBinaryPath() string {
	return c.binaryPath
}

// GetVersion returns the MediaInfo version by running mediainfo --Version
func (c *Client) GetVersion() (string, error) {
	cmd := exec.Command(c.binaryPath, "--Version")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get mediainfo version: %w, stderr: %s", err, stderr.String())
	}
	
	// MediaInfo version output format: "MediaInfoLib - v23.09"
	versionOutput := strings.TrimSpace(stdout.String())
	// Extract version number if possible
	if strings.Contains(versionOutput, "v") {
		parts := strings.Split(versionOutput, "v")
		if len(parts) > 1 {
			version := strings.Fields(parts[1])[0]
			return version, nil
		}
	}
	return versionOutput, nil
}

// Analyze runs MediaInfo on a file and returns the parsed result
func (c *Client) Analyze(filePath string) (*Result, error) {
	logger.Debug("running mediainfo analysis",
		zap.String("file", filePath),
		zap.String("binary", c.binaryPath),
	)

	cmd := exec.Command(c.binaryPath, "--Output=JSON", filePath)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		logger.Error("mediainfo execution failed",
			zap.String("file", filePath),
			zap.String("stderr", stderr.String()),
			zap.Error(err),
		)
		return nil, fmt.Errorf("mediainfo failed: %w, stderr: %s", err, stderr.String())
	}

	var result Result
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		logger.Error("failed to parse mediainfo JSON",
			zap.String("file", filePath),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to parse mediainfo JSON: %w", err)
	}

	logger.Debug("mediainfo analysis complete",
		zap.String("file", filePath),
		zap.Int("tracks", len(result.Media.Track)),
	)

	return &result, nil
}

// HasClosedCaptions checks if the result contains closed captions (CEA-608/708)
func (r *Result) HasClosedCaptions() bool {
	return len(r.GetCaptionInfo()) > 0
}

// GetCaptionInfo extracts closed caption information from the MediaInfo result
func (r *Result) GetCaptionInfo() []CaptionInfo {
	var captions []CaptionInfo
	ccIndex := 1 // For CEA-608, assign CC1, CC2, etc.
	serviceIndex := 1 // For CEA-708, assign SERVICE1, SERVICE2, etc.

	for _, track := range r.Media.Track {
		if track.Type == "Text" || track.Type == "Other" {
			format := strings.ToUpper(track.Format)
			if strings.Contains(format, "EIA-608") ||
				strings.Contains(format, "CEA-708") ||
				strings.Contains(format, "DTVCC") {
				instreamID := ""

				// First priority: Extract from ID field (e.g., "481 (0x1E1)-CC1" -> "CC1")
				if track.ID != "" {
					// ID format: "481 (0x1E1)-CC1" or "481 (0x1E1)-CC3"
					// Extract the part after the last dash
					parts := strings.Split(track.ID, "-")
					if len(parts) > 0 {
						lastPart := strings.ToUpper(strings.TrimSpace(parts[len(parts)-1]))
						// Check if it matches CC1-CC4 or SERVICE1-SERVICE6 pattern
						if strings.HasPrefix(lastPart, "CC") || strings.HasPrefix(lastPart, "SERVICE") {
							instreamID = lastPart
						}
					}
				}

				// Second priority: Try to extract from CodecID if available
				if instreamID == "" && track.CodecID != "" {
					codecID := strings.ToUpper(track.CodecID)
					if strings.Contains(codecID, "CC1") || strings.Contains(codecID, "CC2") ||
						strings.Contains(codecID, "CC3") || strings.Contains(codecID, "CC4") {
						// Extract CC1-CC4 from CodecID
						for _, cc := range []string{"CC1", "CC2", "CC3", "CC4"} {
							if strings.Contains(codecID, cc) {
								instreamID = cc
								break
							}
						}
					} else if strings.Contains(codecID, "SERVICE") {
						// Extract SERVICE1-SERVICE6 from CodecID
						for i := 1; i <= 6; i++ {
							service := fmt.Sprintf("SERVICE%d", i)
							if strings.Contains(codecID, service) {
								instreamID = service
								break
							}
						}
					}
				}

				// Third priority: Infer based on format and order (fallback)
				if instreamID == "" {
					if strings.Contains(format, "EIA-608") || strings.Contains(format, "CEA-608") {
						if ccIndex <= 4 {
							instreamID = fmt.Sprintf("CC%d", ccIndex)
							ccIndex++
						}
					} else if strings.Contains(format, "CEA-708") || strings.Contains(format, "DTVCC") {
						if serviceIndex <= 6 {
							instreamID = fmt.Sprintf("SERVICE%d", serviceIndex)
							serviceIndex++
						}
					}
				}

				captions = append(captions, CaptionInfo{
					Format:     track.Format,
					MuxingMode: track.MuxingMode,
					Language:   track.Language,
					InstreamID: instreamID,
				})
			}
		}
	}

	return captions
}
