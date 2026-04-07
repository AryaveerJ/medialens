# Feature: MediaInfo Client Wrapper

## Purpose
Create a wrapper around the MediaInfo CLI tool that executes mediainfo commands, parses JSON output, and provides helper methods for detecting closed captions (CEA-608/708).

## Dependencies
- Stage 2: Core Models and Types

## Implementation Details

### Files to Create
- `pkg/mediainfo/client.go` - CLI wrapper with Analyze() method
- `pkg/mediainfo/types.go` - MediaInfoResult structures matching JSON output
- `pkg/mediainfo/parser.go` - JSON parsing logic
- Helper methods: HasClosedCaptions(), GetCaptionInfo()

### Client Interface
```go
type Client struct {
    binaryPath string
    timeout    time.Duration
}

func (c *Client) Analyze(filePath string) (*Result, error)
```

### MediaInfo JSON Structure
MediaInfo outputs JSON with this structure:
```json
{
  "media": {
    "track": [
      {
        "@type": "Text",
        "Format": "EIA-608",
        "MuxingMode": "SCTE 128 / DTVCC Transport",
        "Language": "eng"
      }
    ]
  }
}
```

### Caption Detection
- Check for tracks with Type "Text" or "Other"
- Look for Format containing "EIA-608", "CEA-708", or "DTVCC"
- Extract caption information (format, muxing mode, language)

## Test Plan

### Unit Tests
1. Test JSON parsing with sample MediaInfo output
2. Test caption detection logic
3. Test error handling (mediainfo not found, invalid JSON, etc.)
4. Test timeout handling
5. Integration test with real mediainfo CLI (if available)

### Test Fixtures
- `test/fixtures/mediainfo/sample_output.json` - Sample MediaInfo JSON
- `test/fixtures/mediainfo/sample_with_cc.json` - MediaInfo output with captions
- `test/fixtures/mediainfo/sample_without_cc.json` - MediaInfo output without captions

### Acceptance Criteria
- [ ] Client can execute mediainfo CLI
- [ ] JSON parsing works correctly
- [ ] Caption detection helpers work
- [ ] Error handling is comprehensive
- [ ] Unit tests with >80% coverage

## Example Output

```go
client := mediainfo.NewClient("mediainfo")
result, err := client.Analyze("segment.ts")
if err != nil {
    return err
}

if result.HasClosedCaptions() {
    captions := result.GetCaptionInfo()
    // Process captions...
}
```
