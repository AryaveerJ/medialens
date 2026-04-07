package models

// MasterPlaylist represents an HLS master playlist
type MasterPlaylist struct {
	// URL is the URL of the master playlist
	URL string `json:"url"`
	
	// Variants is the list of variant streams
	Variants []Variant `json:"variants"`
	
	// ClosedCaptionGroups contains closed caption groups defined in EXT-X-MEDIA tags
	ClosedCaptionGroups []ClosedCaptionGroup `json:"closed_caption_groups,omitempty"`
}

// ClosedCaptionGroup represents a closed caption group from EXT-X-MEDIA tags
type ClosedCaptionGroup struct {
	// GroupID is the GROUP-ID attribute value
	GroupID string `json:"group_id"`
	
	// Captions contains the closed caption alternatives in this group
	Captions []ClosedCaptionAlternative `json:"captions"`
}

// ClosedCaptionAlternative represents a single closed caption alternative in a group
type ClosedCaptionAlternative struct {
	// GroupID is the GROUP-ID (same for all alternatives in a group)
	GroupID string `json:"group_id"`
	
	// Language is the LANGUAGE attribute (e.g., "en", "es")
	Language string `json:"language"`
	
	// Name is the NAME attribute (human-readable name)
	Name string `json:"name"`
	
	// InstreamID is the INSTREAM-ID attribute (for CEA-708, e.g., "CC1", "SERVICE1")
	InstreamID string `json:"instream_id,omitempty"`
	
	// Default indicates if this is the default caption track
	Default bool `json:"default"`
	
	// Autoselect indicates if this track can be auto-selected
	Autoselect bool `json:"autoselect"`
}

// MediaPlaylist represents an HLS media playlist
type MediaPlaylist struct {
	// URL is the URL of the media playlist
	URL string `json:"url"`
	
	// Duration is the target duration in seconds
	Duration float64 `json:"duration"`
	
	// Segments is the list of segments in this playlist
	Segments []Segment `json:"segments"`
}

// Validate checks if the master playlist has valid data
func (m *MasterPlaylist) Validate() error {
	if m.URL == "" {
		return ErrInvalidPlaylistURL
	}
	for i := range m.Variants {
		if err := m.Variants[i].Validate(); err != nil {
			return err
		}
	}
	return nil
}

// Validate checks if the media playlist has valid data
func (m *MediaPlaylist) Validate() error {
	if m.URL == "" {
		return ErrInvalidPlaylistURL
	}
	for i := range m.Segments {
		if err := m.Segments[i].Validate(); err != nil {
			return err
		}
	}
	return nil
}
