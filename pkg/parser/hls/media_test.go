package hls

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHLSParser_ParseMedia(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/media.m3u8" {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Write([]byte(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:5
#EXT-X-MEDIA-SEQUENCE:0
#EXTINF:5.0,
seg0.ts
#EXTINF:5.0,
seg1.ts
#EXTINF:5.0,
seg2.ts
#EXT-X-ENDLIST`))
		}
	}))
	defer server.Close()

	parser := NewHLSParser()
	media, err := parser.ParseMedia(server.URL + "/media.m3u8")
	require.NoError(t, err)

	assert.Equal(t, server.URL+"/media.m3u8", media.URL)
	assert.Equal(t, 5.0, media.Duration)
	assert.Len(t, media.Segments, 3)

	// Check MSQ tracking
	assert.Equal(t, uint64(0), media.Segments[0].MSQ)
	assert.Equal(t, uint64(1), media.Segments[1].MSQ)
	assert.Equal(t, uint64(2), media.Segments[2].MSQ)

	// Check segment URLs
	assert.Contains(t, media.Segments[0].URL, "seg0.ts")
	assert.Contains(t, media.Segments[1].URL, "seg1.ts")
}

func TestHLSParser_ParseMedia_WithMSQ(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Write([]byte(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:5
#EXT-X-MEDIA-SEQUENCE:100
#EXTINF:5.0,
seg100.ts
#EXTINF:5.0,
seg101.ts
#EXT-X-ENDLIST`))
	}))
	defer server.Close()

	parser := NewHLSParser()
	media, err := parser.ParseMedia(server.URL + "/media.m3u8")
	require.NoError(t, err)

	assert.Equal(t, uint64(100), media.Segments[0].MSQ)
	assert.Equal(t, uint64(101), media.Segments[1].MSQ)
}
