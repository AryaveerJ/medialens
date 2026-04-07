package models

// Segment represents a single media segment in an HLS stream
type Segment struct {
	// MSQ is the Media Sequence Number, used to track segment order
	MSQ uint64 `json:"msq"`
	
	// URL is the absolute or relative URL of the segment
	URL string `json:"url"`
	
	// Duration is the segment duration in seconds
	Duration float64 `json:"duration"`
}

// Validate checks if the segment has valid data
func (s *Segment) Validate() error {
	if s.URL == "" {
		return ErrInvalidSegmentURL
	}
	if s.Duration <= 0 {
		return ErrInvalidSegmentDuration
	}
	return nil
}
