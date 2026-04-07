package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMasterPlaylist_Validate(t *testing.T) {
	tests := []struct {
		name    string
		playlist MasterPlaylist
		wantErr error
	}{
		{
			name: "valid master playlist",
			playlist: MasterPlaylist{
				URL: "https://example.com/master.m3u8",
				Variants: []Variant{
					{
						VariantID:   "variant_1080p",
						Bandwidth:   5000000,
						PlaylistURL: "https://example.com/1080p.m3u8",
					},
				},
			},
			wantErr: nil,
		},
		{
			name: "empty URL",
			playlist: MasterPlaylist{
				URL:      "",
				Variants: []Variant{},
			},
			wantErr: ErrInvalidPlaylistURL,
		},
		{
			name: "invalid variant",
			playlist: MasterPlaylist{
				URL: "https://example.com/master.m3u8",
				Variants: []Variant{
					{
						VariantID:   "",
						Bandwidth:   5000000,
						PlaylistURL: "https://example.com/1080p.m3u8",
					},
				},
			},
			wantErr: ErrInvalidVariantID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.playlist.Validate()
			if tt.wantErr != nil {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestMediaPlaylist_Validate(t *testing.T) {
	tests := []struct {
		name    string
		playlist MediaPlaylist
		wantErr error
	}{
		{
			name: "valid media playlist",
			playlist: MediaPlaylist{
				URL:      "https://example.com/media.m3u8",
				Duration: 5.0,
				Segments: []Segment{
					{
						MSQ:      0,
						URL:      "https://example.com/seg0.ts",
						Duration: 5.0,
					},
				},
			},
			wantErr: nil,
		},
		{
			name: "empty URL",
			playlist: MediaPlaylist{
				URL:      "",
				Duration: 5.0,
				Segments: []Segment{},
			},
			wantErr: ErrInvalidPlaylistURL,
		},
		{
			name: "invalid segment",
			playlist: MediaPlaylist{
				URL:      "https://example.com/media.m3u8",
				Duration: 5.0,
				Segments: []Segment{
					{
						MSQ:      0,
						URL:      "",
						Duration: 5.0,
					},
				},
			},
			wantErr: ErrInvalidSegmentURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.playlist.Validate()
			if tt.wantErr != nil {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
