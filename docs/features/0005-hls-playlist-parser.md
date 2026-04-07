# Feature: HLS Playlist Parser

## Purpose
Implement HLS playlist parsing for both master and media playlists using the grafov/m3u8 library. Extract variants, segments, and track MSQ (Media Sequence Number).

## Dependencies
- Stage 2: Core Models and Types

## Implementation Details

### Files to Create
- `pkg/parser/parser.go` - Parser interface
- `pkg/parser/factory.go` - Format detection and parser factory
- `pkg/parser/hls/master.go` - Master playlist parsing
- `pkg/parser/hls/media.go` - Media playlist parsing
- `pkg/parser/hls/types.go` - HLS-specific types

### Parser Interface
```go
type Parser interface {
    ParseMaster(url string) (*models.MasterPlaylist, error)
    ParseMedia(url string) (*models.MediaPlaylist, error)
}
```

### URL Resolution
- Handle relative URLs (resolve against playlist URL)
- Handle absolute URLs
- Support HTTP and HTTPS

### MSQ Tracking
- Extract Media Sequence Number from media playlists
- Track segment order using MSQ

## Test Plan

### Unit Tests
1. Test master playlist parsing with fixture
2. Test media playlist parsing with fixture
3. Test URL resolution (relative/absolute)
4. Test MSQ extraction
5. Test error handling (invalid playlists, network errors)

### Test Fixtures
- `test/fixtures/hls/vod/master.m3u8` - Sample master playlist
- `test/fixtures/hls/vod/media.m3u8` - Sample media playlist

### Acceptance Criteria
- [ ] Master playlist parsing works
- [ ] Media playlist parsing works
- [ ] URL resolution handles relative/absolute URLs
- [ ] MSQ tracking works correctly
- [ ] Unit tests with >80% coverage

## Example Output

```go
parser := parser.NewHLSParser()
master, err := parser.ParseMaster("https://example.com/master.m3u8")
// Returns MasterPlaylist with variants

media, err := parser.ParseMedia("https://example.com/media.m3u8")
// Returns MediaPlaylist with segments and MSQ
```
