package caption

import "github.com/AryaveerJ/medialens/pkg/mediainfo"

// SegmentResult represents the analysis result for a single segment
type SegmentResult struct {
	// Segment identification
	MSQ         uint64                `json:"msq"`
	SegmentURL  string                `json:"segment_url"`
	Duration    float64               `json:"duration"`
	// Detection result
	CCDetected  bool                  `json:"cc_detected"`
	CaptionInfo []mediainfo.CaptionInfo `json:"caption_info,omitempty"`
	Error       string                `json:"error,omitempty"`
}

// LanguageInstreamAvailability represents availability for a specific language/instream_id combination
type LanguageInstreamAvailability struct {
	Language          string  `json:"language"`
	InstreamID        string  `json:"instream_id"`
	Format            string  `json:"format"`
	PresentCount      int     `json:"present_count"`
	AbsentCount       int     `json:"absent_count"`
	TotalSegments     int     `json:"total_segments"`
	AvailabilityPct   float64 `json:"availability_percentage"`
}

// CaptionAvailability represents availability for a specific closed caption (instream_id/language combination)
// This is the same structure as LanguageInstreamAvailability but with a clearer name for the API
type CaptionAvailability struct {
	// Identification fields
	GroupID          string  `json:"group_id,omitempty"`
	InstreamID       string  `json:"instream_id"`
	Language         string  `json:"language"`
	Format           string  `json:"format"`
	// Counts
	TotalSegments    int     `json:"total_segments"`
	PresentCount     int     `json:"present_count"`
	AbsentCount      int     `json:"absent_count"`
	// Percentage
	AvailabilityPct  float64 `json:"availability_percentage"`
}

// AggregatedResult represents aggregated results across all segments
type AggregatedResult struct {
	// Summary metrics
	TotalSegments    int             `json:"total_segments"`
	SegmentsAnalyzed int             `json:"segments_analyzed"`
	// Segment details
	PresentSegments  []SegmentResult `json:"present"`
	AbsentSegments   []SegmentResult `json:"absent"`
	ErrorSegments    []SegmentResult `json:"errors"`
	// Per-caption availability
	CaptionAvailability []CaptionAvailability `json:"caption_availability,omitempty"`
}
