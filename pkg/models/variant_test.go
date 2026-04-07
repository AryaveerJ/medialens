package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVariant_Validate(t *testing.T) {
	tests := []struct {
		name    string
		variant Variant
		wantErr error
	}{
		{
			name: "valid variant",
			variant: Variant{
				VariantID:   "variant_1080p",
				Bandwidth:   5000000,
				Resolution:  "1920x1080",
				Codecs:      "avc1.640028,mp4a.40.2",
				FrameRate:   30.0,
				PlaylistURL: "https://example.com/1080p.m3u8",
			},
			wantErr: nil,
		},
		{
			name: "empty variant ID",
			variant: Variant{
				VariantID:   "",
				Bandwidth:   5000000,
				PlaylistURL: "https://example.com/1080p.m3u8",
			},
			wantErr: ErrInvalidVariantID,
		},
		{
			name: "zero bandwidth",
			variant: Variant{
				VariantID:   "variant_1080p",
				Bandwidth:   0,
				PlaylistURL: "https://example.com/1080p.m3u8",
			},
			wantErr: ErrInvalidBandwidth,
		},
		{
			name: "empty playlist URL",
			variant: Variant{
				VariantID:   "variant_1080p",
				Bandwidth:   5000000,
				PlaylistURL: "",
			},
			wantErr: ErrInvalidPlaylistURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.variant.Validate()
			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestVariant_JSON(t *testing.T) {
	variant := Variant{
		VariantID:   "variant_1080p",
		Bandwidth:   5000000,
		Resolution:  "1920x1080",
		Codecs:      "avc1.640028,mp4a.40.2",
		FrameRate:   30.0,
		PlaylistURL: "https://example.com/1080p.m3u8",
		DurationSec: 3600.0,
		SegmentCount: 720,
	}

	data, err := json.Marshal(variant)
	require.NoError(t, err)

	var unmarshaled Variant
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, variant.VariantID, unmarshaled.VariantID)
	assert.Equal(t, variant.Bandwidth, unmarshaled.Bandwidth)
	assert.Equal(t, variant.Resolution, unmarshaled.Resolution)
}
