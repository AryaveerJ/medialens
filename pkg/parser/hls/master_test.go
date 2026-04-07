package hls

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHLSParser_ParseMaster(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/master.m3u8" {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Write([]byte(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080,CODECS="avc1.640028,mp4a.40.2",FRAME-RATE=30.0
1080p.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=2500000,RESOLUTION=1280x720,CODECS="avc1.64001f,mp4a.40.2",FRAME-RATE=30.0
720p.m3u8`))
		}
	}))
	defer server.Close()

	parser := NewHLSParser()
	master, err := parser.ParseMaster(server.URL + "/master.m3u8")
	require.NoError(t, err)

	assert.Equal(t, server.URL+"/master.m3u8", master.URL)
	assert.Len(t, master.Variants, 2)

	// Check first variant
	variant1 := master.Variants[0]
	assert.Equal(t, uint32(5000000), variant1.Bandwidth)
	assert.Equal(t, "1920x1080", variant1.Resolution)
	assert.Equal(t, "avc1.640028,mp4a.40.2", variant1.Codecs)
	assert.Equal(t, 30.0, variant1.FrameRate)
	assert.Contains(t, variant1.PlaylistURL, "1080p.m3u8")
}

func TestHLSParser_ParseMaster_WithFixture(t *testing.T) {
	// Test with a properly formatted master playlist
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/master.m3u8" {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Write([]byte(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080,CODECS="avc1.640028,mp4a.40.2",FRAME-RATE=30.0
1080p.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=2500000,RESOLUTION=1280x720,CODECS="avc1.64001f,mp4a.40.2",FRAME-RATE=30.0
720p.m3u8`))
		}
	}))
	defer server.Close()

	parser := NewHLSParser()
	master, err := parser.ParseMaster(server.URL + "/master.m3u8")
	require.NoError(t, err)

	assert.NotNil(t, master)
	assert.Greater(t, len(master.Variants), 0)
}
