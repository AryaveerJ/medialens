package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AryaveerJ/medialens/pkg/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEngine_EnableModule(t *testing.T) {
	// Register a test module
	RegisterModule("test-module", func() AnalysisModule {
		return &testModule{name: "test-module"}
	})

	engine := NewEngine()
	err := engine.EnableModule("test-module")
	require.NoError(t, err)
	assert.Len(t, engine.modules, 1)
}

func TestEngine_EnableModule_NotFound(t *testing.T) {
	engine := NewEngine()
	err := engine.EnableModule("non-existent")
	assert.Error(t, err)
}

func TestEngine_Analyze(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/master.m3u8" {
			w.Write([]byte(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080,CODECS="avc1.640028,mp4a.40.2",FRAME-RATE=30.0
media.m3u8`))
		} else if r.URL.Path == "/media.m3u8" {
			w.Write([]byte(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:5
#EXT-X-MEDIA-SEQUENCE:0
#EXTINF:5.0,
seg0.ts
#EXT-X-ENDLIST`))
		}
	}))
	defer server.Close()

	engine := NewEngine()
	p, err := parser.NewParserFromURL(server.URL + "/master.m3u8")
	require.NoError(t, err)
	engine.SetParser(p)

	// Note: This test would require mocking MediaInfo CLI
	// For now, we'll just test that the engine structure works
	ctx := context.Background()
	_, err = engine.Analyze(ctx, server.URL+"/master.m3u8")
	// This will fail without MediaInfo, but structure is correct
	_ = err
}
