package mediainfo

// Result represents the parsed JSON output from MediaInfo
type Result struct {
	Media Media `json:"media"`
}

// Media contains the track information
type Media struct {
	Track []Track `json:"track"`
}

// Track represents a single track in the media file
type Track struct {
	Type       string `json:"@type"`
	ID         string `json:"ID,omitempty"` // ID field may contain instream_id (e.g., "481 (0x1E1)-CC1")
	Format     string `json:"Format"`
	CodecID    string `json:"CodecID"`
	MuxingMode string `json:"MuxingMode"`
	Language   string `json:"Language"`
	Duration   string `json:"Duration"`
	BitRate    string `json:"BitRate"`
	Width      string `json:"Width"`
	Height     string `json:"Height"`
	FrameRate  string `json:"FrameRate"`
	Channels   string `json:"Channels"`
	SamplingRate string `json:"SamplingRate"`
}

// CaptionInfo contains information about detected closed captions
type CaptionInfo struct {
	Format     string `json:"format"`
	MuxingMode string `json:"muxing_mode"`
	Language   string `json:"language"`
	InstreamID string `json:"instream_id,omitempty"` // For CEA-708: CC1, CC2, CC3, CC4, SERVICE1-6
}
