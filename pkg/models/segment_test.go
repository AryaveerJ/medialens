package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSegment_Validate(t *testing.T) {
	tests := []struct {
		name    string
		segment Segment
		wantErr error
	}{
		{
			name: "valid segment",
			segment: Segment{
				MSQ:      0,
				URL:      "https://example.com/seg0.ts",
				Duration: 5.0,
			},
			wantErr: nil,
		},
		{
			name: "empty URL",
			segment: Segment{
				MSQ:      0,
				URL:      "",
				Duration: 5.0,
			},
			wantErr: ErrInvalidSegmentURL,
		},
		{
			name: "zero duration",
			segment: Segment{
				MSQ:      0,
				URL:      "https://example.com/seg0.ts",
				Duration: 0,
			},
			wantErr: ErrInvalidSegmentDuration,
		},
		{
			name: "negative duration",
			segment: Segment{
				MSQ:      0,
				URL:      "https://example.com/seg0.ts",
				Duration: -1.0,
			},
			wantErr: ErrInvalidSegmentDuration,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.segment.Validate()
			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSegment_JSON(t *testing.T) {
	segment := Segment{
		MSQ:      42,
		URL:      "https://example.com/seg42.ts",
		Duration: 5.5,
	}

	data, err := json.Marshal(segment)
	require.NoError(t, err)

	var unmarshaled Segment
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, segment.MSQ, unmarshaled.MSQ)
	assert.Equal(t, segment.URL, unmarshaled.URL)
	assert.Equal(t, segment.Duration, unmarshaled.Duration)
}
