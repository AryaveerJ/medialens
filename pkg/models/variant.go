package models

// Variant represents a single variant stream in an HLS master playlist
type Variant struct {
	// VariantID is a unique identifier for this variant (e.g., "variant_1080p")
	VariantID string `json:"variant_id"`
	
	// Bandwidth is the peak bitrate in bits per second
	Bandwidth uint32 `json:"bandwidth"`
	
	// Resolution is the video resolution (e.g., "1920x1080")
	Resolution string `json:"resolution"`
	
	// Codecs is the codec string (e.g., "avc1.640028,mp4a.40.2")
	Codecs string `json:"codecs"`
	
	// FrameRate is the video frame rate
	FrameRate float64 `json:"frame_rate"`
	
	// PlaylistURL is the URL to the media playlist for this variant
	PlaylistURL string `json:"playlist_url"`
	
	// DurationSec is the total duration of the variant in seconds
	DurationSec float64 `json:"duration_seconds"`
	
	// SegmentCount is the number of segments in this variant
	SegmentCount int `json:"segment_count"`
	
	// ClosedCaptionGroupID is the ID of the closed caption group this variant references (from CLOSED-CAPTIONS attribute)
	ClosedCaptionGroupID string `json:"closed_caption_group_id,omitempty"`
	
	// ClosedCaptionInfo contains the closed caption information for this variant
	// It has separate arrays for master manifest info and detected segment info
	ClosedCaptionInfo *ClosedCaptionInfoContainer `json:"closed_caption_info,omitempty"`
}

// ClosedCaptionInfoContainer contains closed caption information from both master manifest and segments
type ClosedCaptionInfoContainer struct {
	// Master contains closed caption information from the master manifest
	Master []ClosedCaptionInfo `json:"master"`
	
	// Segments contains closed caption information detected in segments
	Segments []ClosedCaptionInfo `json:"segments"`
}

// ClosedCaptionInfo represents closed caption information detected in a variant
type ClosedCaptionInfo struct {
	// Identification fields
	InstreamID string `json:"instream_id"`
	Language   string `json:"language"`
	Name       string `json:"name,omitempty"`
	// Technical details
	Format     string `json:"format"`
	MuxingMode string `json:"muxing_mode,omitempty"`
}

// Validate checks if the variant has valid data
func (v *Variant) Validate() error {
	if v.VariantID == "" {
		return ErrInvalidVariantID
	}
	if v.Bandwidth == 0 {
		return ErrInvalidBandwidth
	}
	if v.PlaylistURL == "" {
		return ErrInvalidPlaylistURL
	}
	return nil
}
