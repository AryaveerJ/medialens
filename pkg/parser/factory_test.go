package parser

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDetectFormat(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    string
		wantErr bool
	}{
		{
			name:    "m3u8 extension",
			url:     "https://example.com/master.m3u8",
			want:    "hls",
			wantErr: false,
		},
		{
			name:    "m3u8 in path",
			url:     "https://example.com/playlist/master.m3u8",
			want:    "hls",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			format, err := DetectFormat(tt.url)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, format)
			}
		})
	}
}

func TestDetectFormat_ContentType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Write([]byte("#EXTM3U"))
	}))
	defer server.Close()

	format, err := DetectFormat(server.URL)
	require.NoError(t, err)
	assert.Equal(t, "hls", format)
}

func TestNewParser(t *testing.T) {
	parser, err := NewParser("hls")
	require.NoError(t, err)
	assert.NotNil(t, parser)

	_, err = NewParser("unknown")
	assert.Error(t, err)
}

func TestNewParserFromURL(t *testing.T) {
	parser, err := NewParserFromURL("https://example.com/master.m3u8")
	require.NoError(t, err)
	assert.NotNil(t, parser)
}
