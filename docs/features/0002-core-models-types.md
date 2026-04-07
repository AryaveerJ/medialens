# Feature: Core Models and Types

## Purpose
Define the core data structures used throughout MediaLens: segments, variants, playlists, and reports. These models form the foundation for all analysis operations.

## Dependencies
- Stage 1: Project Foundation

## Implementation Details

### Files to Create
- `pkg/models/segment.go` - Segment model with MSQ, URL, Duration
- `pkg/models/variant.go` - Variant model with bandwidth, resolution, codecs
- `pkg/models/playlist.go` - Playlist models (master/media)
- `pkg/models/report.go` - Report structures matching JSON schema

### Segment Model
```go
type Segment struct {
    MSQ      uint64  // Media Sequence Number
    URL      string  // Segment URL
    Duration float64 // Segment duration in seconds
}
```

### Variant Model
```go
type Variant struct {
    VariantID  string
    Bandwidth  uint32
    Resolution string
    Codecs     string
    FrameRate  float64
    PlaylistURL string
    DurationSec float64
    SegmentCount int
}
```

### Playlist Models
```go
type MasterPlaylist struct {
    URL      string
    Variants []Variant
}

type MediaPlaylist struct {
    URL      string
    Duration float64
    Segments []Segment
}
```

### Report Models
Structures matching the JSON schema from README.md:
- AnalysisMetadata
- Input
- VariantReport
- CaptionAnalysisResult
- Summary

## Test Plan

### Unit Tests
1. Test Segment creation and validation
2. Test Variant creation and validation
3. Test Playlist models (master/media)
4. Test JSON marshaling/unmarshaling for all models
5. Test validation logic (e.g., MSQ must be non-negative)

### Acceptance Criteria
- [ ] All model files created
- [ ] Unit tests written with >80% coverage
- [ ] JSON marshaling/unmarshaling works correctly
- [ ] Validation logic prevents invalid data

## Example Output

```go
// Test segment creation
segment := &Segment{
    MSQ:      0,
    URL:      "https://example.com/seg0.ts",
    Duration: 5.0,
}
assert.Equal(t, uint64(0), segment.MSQ)
```
