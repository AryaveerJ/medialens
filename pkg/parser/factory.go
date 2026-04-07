package parser

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/AryaveerJ/medialens/pkg/parser/hls"
)

// DetectFormat detects the playlist format from the URL or content
func DetectFormat(url string) (string, error) {
	// For now, we only support HLS
	// In the future, we can detect DASH, etc.
	if strings.HasSuffix(url, ".m3u8") || strings.Contains(url, ".m3u8") {
		return "hls", nil
	}

	// Try fetching and checking content
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch playlist: %w", err)
	}
	defer resp.Body.Close()

	// Check content type or first few bytes
	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/vnd.apple.mpegurl") ||
		strings.Contains(contentType, "application/x-mpegURL") {
		return "hls", nil
	}

	return "", fmt.Errorf("unknown playlist format")
}

// NewParser creates a parser for the given format
func NewParser(format string) (Parser, error) {
	switch format {
	case "hls":
		p := hls.NewHLSParser()
		return p, nil
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}

// NewParserFromURL creates a parser by detecting the format from the URL
func NewParserFromURL(url string) (Parser, error) {
	format, err := DetectFormat(url)
	if err != nil {
		return nil, err
	}

	return NewParser(format)
}
