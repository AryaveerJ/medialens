# MediaLens - Streaming Analysis Tool

## Project Overview
Build a modular, high-performance streaming analysis tool that can analyze various aspects of HLS/DASH streams (VOD and Live). The tool uses a plugin architecture where different analysis modules can be enabled/disabled. **Phase 1 implementation focuses on closed caption analysis only.**

## Philosophy
**General Tool + Pluggable Analysis Modules**

Instead of building a caption-specific tool, we're building a general streaming analysis framework where:
- Core engine handles playlist parsing, segment downloading, and orchestration
- Analysis modules are plugins that examine specific aspects (captions, audio, video quality, etc.)
- Users can enable/disable analysis modules as needed
- Easy to extend with new analysis capabilities

## Technology Stack
- **Language:** Golang 1.21+
- **Stream Info:** MediaInfo CLI for extracting stream metadata
- **Concurrency:** Goroutines with worker pools
- **Output:** JSON, YAML, or custom formats
- **Architecture:** Plugin-based with clean interfaces

## Supported Input Formats

### Phase 1 (Initial)
- HLS VOD (HTTP Live Streaming - Video on Demand)

### Phase 2 (Future)
- HLS Live/Linear
- DASH VOD (Dynamic Adaptive Streaming over HTTP)
- DASH Live

## Analysis Modules Architecture

### 1. Core Framework
The core framework handles:
- Playlist parsing (master/manifest and media playlists)
- Variant/representation extraction
- Segment inventory management
- Concurrent segment downloading
- Analysis module orchestration
- Result aggregation and reporting

### 2. Analysis Module Interface

```go
// AnalysisModule is the interface all analysis plugins must implement
type AnalysisModule interface {
    // Name returns the module identifier
    Name() string
    
    // Description returns what this module analyzes
    Description() string
    
    // Initialize prepares the module with configuration
    Initialize(config ModuleConfig) error
    
    // AnalyzeSegment processes a single segment
    // Returns module-specific analysis result
    AnalyzeSegment(ctx context.Context, segment *Segment) (interface{}, error)
    
    // AggregateResults combines results from all segments
    AggregateResults(results []interface{}) (interface{}, error)
    
    // GenerateReport produces the final output for this module
    GenerateReport(aggregated interface{}) (ModuleReport, error)
    
    // Cleanup releases resources
    Cleanup() error
}

// ModuleConfig holds module-specific configuration
type ModuleConfig struct {
    Enabled     bool
    WorkerCount int
    Options     map[string]interface{}
}
```

### 3. Built-in Analysis Modules

#### Phase 1 (Initial - Closed Captions Only)

**1. Caption Analysis Module** (`caption-analyzer`)
- Detects and validates closed captions (CEA-608/708) embedded in video segments
- Tracks presence/absence by MSQ (Media Sequence Number)
- Uses MediaInfo for caption detection
- **Note:** Subtitle analysis (WebVTT, SRT, TTML) is planned for Phase 2

#### Phase 2 (Future Modules)

**2. Stream Info Module** (`stream-info`)
- Uses MediaInfo to extract stream metadata
- Codec information (video, audio)
- Bitrate, resolution, frame rate
- Container format details

**3. Subtitle Analysis** (Future)
- WebVTT, SRT, TTML subtitle track analysis
- Subtitle validation and parsing

**3. Audio Analysis Module** (`audio-analyzer`)
- Audio track presence/absence
- Codec validation
- Audio level analysis
- Language track verification

**4. Video Quality Module** (`video-quality`)
- Bitrate analysis
- Resolution validation
- Frame rate consistency
- I-frame detection

**5. ABR Analysis Module** (`abr-analyzer`)
- Ladder validation (bitrate progression)
- Variant switching points
- Segment duration consistency
- Discontinuity analysis

**6. DRM Analysis Module** (`drm-analyzer`)
- Encryption detection
- Key rotation analysis
- DRM system identification

**7. Ad Insertion Module** (`ad-analyzer`)
- SCTE-35 marker detection
- Ad break analysis
- Slate detection

## Output JSON Schema

The tool generates a modular report where each analysis module contributes its section:

```json
{
  "analysis_metadata": {
    "tool_name": "medialens",
    "tool_version": "1.0.0",
    "analysis_timestamp": "2026-02-05T10:30:00Z",
    "total_processing_time_ms": 3450,
    "config": {
      "worker_count": 16,
      "timeout": "10s",
      "enabled_modules": ["caption-analyzer"]
    }
  },
  
  "input": {
    "url": "https://example.com/master.m3u8",
    "type": "HLS_VOD",
    "detected_format": "HLS"
  },
  
  "variants": [
    {
      "variant_id": "variant_1080p",
      "bandwidth": 5000000,
      "resolution": "1920x1080",
      "codecs": "avc1.640028,mp4a.40.2",
      "frame_rate": 30.0,
      "playlist_url": "https://example.com/1080p.m3u8",
      "duration_seconds": 3600.0,
      "segment_count": 720,
      
      "analysis_results": {
        "caption-analyzer": {
          "module_version": "1.0.0",
          "processing_time_ms": 2100,
          "status": "completed",
          "data": {
            "caption_streams": [
              {
                "stream_type": "CLOSED-CAPTIONS",
                "caption_id": "cc1_eng",
                "info": {
                  "instream_id": "CC1",
                  "group_id": "cc-group",
                  "language": "eng",
                  "name": "English CC",
                  "format": "CEA-608",
                  "autoselect": true,
                  "default": true
                },
                "analysis": {
                  "total_segments": 720,
                  "segments_analyzed": 720,
                  "present_count": 715,
                  "absent_count": 5,
                  "error_count": 0,
                  "availability_percentage": 99.31
                },
                "present": [
                  {
                    "msq": 0,
                    "segment_url": "https://example.com/1080p/seg0.ts",
                    "duration": 5.0,
                    "cc_detected": true,
                    "cc_service": "CC1",
                    "mediainfo_data": {
                      "format": "EIA-608",
                      "muxing_mode": "SCTE 128 / DTVCC Transport"
                    }
                  },
                  {
                    "msq": 1,
                    "segment_url": "https://example.com/1080p/seg1.ts",
                    "duration": 5.0,
                    "cc_detected": true,
                    "cc_service": "CC1"
                  }
                ],
                "absent": [
                  {
                    "msq": 45,
                    "segment_url": "https://example.com/1080p/seg45.ts",
                    "reason": "No CC data detected by mediainfo",
                    "duration": 5.0
                  }
                ]
              }
            ],
            "summary": {
              "total_caption_streams": 1,
              "streams_by_type": {
                "CLOSED-CAPTIONS": 1
              },
              "overall_availability": 99.31,
              "issues_found": 5
            }
          }
        }
      }
    }
  ],
  
  "summary": {
    "total_variants": 5,
    "modules_executed": 1,
    "modules_succeeded": 1,
    "modules_failed": 0,
    "overall_status": "success",
    "key_findings": [
      "caption-analyzer: 5 segments missing captions across all variants"
    ]
  }
}
```

## MediaInfo Integration

### 1. MediaInfo CLI Usage

```go
// MediaInfoClient wraps mediainfo CLI
type MediaInfoClient struct {
    binaryPath string
    timeout    time.Duration
}

// Analyze runs mediainfo on a segment file
func (m *MediaInfoClient) Analyze(filePath string) (*MediaInfoResult, error) {
    // Run: mediainfo --Output=JSON <file>
    cmd := exec.Command(m.binaryPath, "--Output=JSON", filePath)
    
    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr
    
    if err := cmd.Run(); err != nil {
        return nil, fmt.Errorf("mediainfo failed: %w, stderr: %s", err, stderr.String())
    }
    
    var result MediaInfoResult
    if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
        return nil, fmt.Errorf("failed to parse mediainfo output: %w", err)
    }
    
    return &result, nil
}

// MediaInfoResult represents parsed JSON output from mediainfo
type MediaInfoResult struct {
    Media struct {
        Track []Track `json:"track"`
    } `json:"media"`
}

type Track struct {
    Type              string  `json:"@type"`
    Format            string  `json:"Format"`
    CodecID           string  `json:"CodecID"`
    Duration          float64 `json:"Duration,string"`
    BitRate           int64   `json:"BitRate,string"`
    Width             int     `json:"Width,string"`
    Height            int     `json:"Height,string"`
    FrameRate         float64 `json:"FrameRate,string"`
    Channels          int     `json:"Channels,string"`
    SamplingRate      int     `json:"SamplingRate,string"`
    Language          string  `json:"Language"`
    MuxingMode        string  `json:"MuxingMode"`
    // ... additional fields
}
```

### 2. Stream Info Module Implementation

```go
// StreamInfoModule extracts technical metadata using mediainfo
type StreamInfoModule struct {
    mediaInfo *MediaInfoClient
    config    ModuleConfig
}

func (m *StreamInfoModule) Name() string {
    return "stream-info"
}

func (m *StreamInfoModule) AnalyzeSegment(ctx context.Context, segment *Segment) (interface{}, error) {
    // Download segment to temp file
    tempFile, err := downloadSegment(segment.URL)
    if err != nil {
        return nil, err
    }
    defer os.Remove(tempFile)
    
    // Run mediainfo
    result, err := m.mediaInfo.Analyze(tempFile)
    if err != nil {
        return nil, err
    }
    
    // Extract relevant information
    info := &SegmentStreamInfo{
        MSQ:          segment.MSQ,
        SegmentURL:   segment.URL,
        VideoStreams: extractVideoStreams(result),
        AudioStreams: extractAudioStreams(result),
        DataStreams:  extractDataStreams(result),
    }
    
    return info, nil
}
```

### 3. Caption Analyzer Module with MediaInfo

```go
// CaptionAnalyzerModule analyzes closed caption availability
type CaptionAnalyzerModule struct {
    mediaInfo *MediaInfoClient
    config    ModuleConfig
}

func (m *CaptionAnalyzerModule) Name() string {
    return "caption-analyzer"
}

func (m *CaptionAnalyzerModule) AnalyzeSegment(ctx context.Context, segment *Segment) (interface{}, error) {
    result := &CaptionSegmentResult{
        MSQ:        segment.MSQ,
        SegmentURL: segment.URL,
        Duration:   segment.Duration,
    }
    
    // Download segment to temp file
    tempFile, err := downloadSegment(segment.URL)
    if err != nil {
        result.Error = err.Error()
        return result, nil
    }
    defer os.Remove(tempFile)
    
    // Use mediainfo to detect closed captions
    mediaInfoResult, err := m.mediaInfo.Analyze(tempFile)
    if err != nil {
        result.Error = err.Error()
        return result, nil
    }
    
    // Check for text/caption tracks in mediainfo output
    ccTracks := extractCaptionTracks(mediaInfoResult)
    result.ClosedCaptions = ccTracks
    result.CCDetected = len(ccTracks) > 0
    
    return result, nil
}

// extractCaptionTracks parses mediainfo output for CEA-608/708 captions
func extractCaptionTracks(result *MediaInfoResult) []ClosedCaptionTrack {
    var tracks []ClosedCaptionTrack
    
    for _, track := range result.Media.Track {
        if track.Type == "Text" || track.Type == "Other" {
            // CEA-608/708 captions only
            format := strings.ToUpper(track.Format)
            if strings.Contains(format, "EIA-608") || 
               strings.Contains(format, "CEA-708") ||
               strings.Contains(format, "DTVCC") {
                tracks = append(tracks, ClosedCaptionTrack{
                    Format:      track.Format,
                    MuxingMode:  track.MuxingMode,
                    Language:    track.Language,
                })
            }
        }
    }
    
    return tracks
}
```

## Technical Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   CLI Entry Point                       │
│  - Parse arguments                                      │
│  - Load configuration                                   │
│  - Initialize modules                                   │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│              Core Analysis Engine                       │
│  - Playlist parsing (HLS/DASH)                          │
│  - Variant/representation extraction                    │
│  - Segment inventory management                         │
│  - Module orchestration                                 │
└────────┬────────────────────────────────┬───────────────┘
         │                                │
┌────────▼─────────┐          ┌───────────▼──────────────┐
│ Playlist Parser  │          │  Segment Downloader      │
│  - HLS Parser    │          │  - HTTP client           │
│  - DASH Parser   │          │  - Retry logic           │
│    (future)      │          │  - Rate limiting         │
└────────┬─────────┘          │  - Temp file mgmt        │
         │                    └───────────┬──────────────┘
         │                                │
┌────────▼────────────────────────────────▼───────────────┐
│           Module Orchestrator (Worker Pool)             │
│  - Distribute segments to analysis modules              │
│  - Manage concurrent processing                         │
│  - Collect results                                      │
└────────┬────────────────────────────────────────────────┘
         │
         ├─────────────────┬──────────────────┬───────────
         │                 │                  │
┌────────▼────────┐ ┌──────▼────────┐ ┌──────▼──────────┐
│  StreamInfo     │ │  Caption      │ │  Future Module  │
│  Module         │ │  Analyzer     │ │  (Audio, Video, │
│  (Future)       │ │  Module       │ │   ABR, etc.)    │
│                 │ │               │ │                 │
│ - MediaInfo CLI │ │ - MediaInfo   │ │                 │
│ - Codec info    │ │ - CC detect   │ │                 │
│ - Metadata      │ │ - CEA-608/708 │ │                 │
│   extraction    │ │   detection   │ │                 │
└────────┬────────┘ └──────┬────────┘ └──────┬──────────┘
         │                 │                  │
         └─────────────────┴──────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────┐
│              Result Aggregator                          │
│  - Collect module results                               │
│  - Calculate summary statistics                         │
│  - Cross-module correlation                             │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│              Report Generator                           │
│  - JSON formatter                                       │
│  - YAML formatter                                       │
│  - Summary generator                                    │
│  - File writer                                          │
└─────────────────────────────────────────────────────────┘
```

## Project Structure

```
medialens/
├── cmd/
│   └── medialens/
│       └── main.go                      # CLI entry point
│
├── pkg/
│   ├── core/
│   │   ├── engine.go                   # Main analysis engine
│   │   ├── module.go                   # Module interface definition
│   │   ├── orchestrator.go             # Module orchestration
│   │   └── registry.go                 # Module registry
│   │
│   ├── parser/
│   │   ├── parser.go                   # Parser interface
│   │   ├── factory.go                  # Format detection
│   │   └── hls/
│   │       ├── master.go               # HLS master playlist
│   │       ├── media.go                # HLS media playlist
│   │       └── types.go                # HLS-specific types
│   │
│   ├── downloader/
│   │   ├── downloader.go               # Segment downloader
│   │   ├── cache.go                    # Optional caching
│   │   └── pool.go                     # Connection pooling
│   │
│   ├── mediainfo/
│   │   ├── client.go                   # MediaInfo CLI wrapper
│   │   ├── parser.go                   # Parse mediainfo JSON
│   │   └── types.go                    # MediaInfo data structures
│   │
│   ├── modules/
│   │   ├── streaminfo/
│   │   │   ├── module.go               # Stream info module
│   │   │   ├── extractor.go            # Metadata extraction
│   │   │   └── types.go                # Module-specific types
│   │   │
│   │   ├── caption/
│   │   │   ├── module.go               # Caption analyzer module
│   │   │   ├── cc_detector.go          # Closed caption detection
│   │   │   └── types.go                # Caption-specific types
│   │   │
│   │   └── README.md                   # Module development guide
│   │
│   ├── reporter/
│   │   ├── reporter.go                 # Reporter interface
│   │   ├── json.go                     # JSON reporter
│   │   ├── yaml.go                     # YAML reporter
│   │   ├── summary.go                  # Summary reporter
│   │   └── types.go                    # Report structures
│   │
│   ├── models/
│   │   ├── playlist.go                 # Playlist models
│   │   ├── variant.go                  # Variant/representation
│   │   ├── segment.go                  # Segment models
│   │   └── report.go                   # Report models
│   │
│   └── util/
│       ├── worker_pool.go              # Generic worker pool
│       ├── retry.go                    # Retry logic
│       ├── rate_limiter.go             # Rate limiting
│       └── msq.go                      # MSQ utilities
│
├── internal/
│   ├── config/
│   │   ├── config.go                   # Configuration structures
│   │   └── loader.go                   # Config file loading
│   │
│   └── version/
│       └── version.go                  # Version information
│
├── test/
│   ├── fixtures/                       # Test playlists/segments
│   │   ├── hls/
│   │   └── segments/
│   ├── integration/                    # Integration tests
│   │   ├── hls_test.go
│   │   └── modules_test.go
│   └── unit/                           # Unit tests
│       ├── parser_test.go
│       └── modules/
│
├── scripts/
│   ├── install_mediainfo.sh            # MediaInfo installation
│   └── generate_test_content.sh        # Test content generation
│
├── config/
│   ├── default.yaml                    # Default configuration
│   └── example.yaml                    # Example configuration
│
├── docs/
│   ├── architecture.md                 # Architecture documentation
│   ├── module_development.md           # Module development guide
│   ├── configuration.md                # Configuration guide
│   └── examples/                       # Usage examples
│
├── go.mod
├── go.sum
├── README.md
└── Makefile
```

## Configuration

### Configuration File (YAML)

```yaml
# config.yaml

# Global settings
global:
  worker_count: 16
  timeout: 10s
  max_retries: 3
  retry_backoff: 2s
  rate_limit: 100  # requests per second, 0 = unlimited
  
# MediaInfo configuration
mediainfo:
  binary_path: "/usr/bin/mediainfo"  # Auto-detect if empty
  timeout: 5s
  output_format: "JSON"

# Module configuration
modules:
  # Caption analyzer module (Phase 1 - Closed Captions Only)
  caption-analyzer:
    enabled: true
    worker_count: 16
    options:
      detect_cea608: true
      detect_cea708: true
      
  # Future modules (disabled by default)
  stream-info:
    enabled: false
    
  audio-analyzer:
    enabled: false
    
  video-quality:
    enabled: false

# Output configuration
output:
  format: "json"  # json, yaml, summary
  path: "./reports"
  filename_template: "{{.timestamp}}_{{.input_hash}}_analysis.json"
  pretty_print: true
  include_segment_details: true  # Include full segment lists
  
# Logging
logging:
  level: "info"  # debug, info, warn, error
  format: "text"  # text, json
  output: "stdout"  # stdout, stderr, file path
  
# Advanced
advanced:
  download_temp_dir: "/tmp/medialens"
  cache_segments: false  # Cache downloaded segments
  cache_dir: "/tmp/medialens-cache"
  concurrent_downloads: 50
  http_client:
    timeout: 30s
    keep_alive: true
    max_idle_conns: 100
```

## CLI Interface

```bash
# Install the tool
go install github.com/AryaveerJ/medialens/cmd/medialens@latest

# Basic usage - analyze with caption module
medialens analyze \
  --url "https://example.com/master.m3u8"

# Specify configuration file
medialens analyze \
  --url "https://example.com/master.m3u8" \
  --config config.yaml

# Override configuration
medialens analyze \
  --url "https://example.com/master.m3u8" \
  --workers 32 \
  --timeout 15s \
  --output report.json

# Summary only (text output)
medialens analyze \
  --url "https://example.com/master.m3u8" \
  --output-format summary

# Analyze specific variant
medialens analyze \
  --url "https://example.com/master.m3u8" \
  --variant "1080p"

# Verbose output
medialens analyze \
  --url "https://example.com/master.m3u8" \
  --verbose

# List available modules
medialens modules list

# Show module information
medialens modules info caption-analyzer

# Validate configuration
medialens config validate --config config.yaml

# Generate default configuration
medialens config init --output config.yaml
```

## MediaInfo Installation

### Automated Installation Script

```bash
#!/bin/bash
# scripts/install_mediainfo.sh

set -e

OS=$(uname -s)
ARCH=$(uname -m)

echo "Installing MediaInfo for $OS ($ARCH)..."

case "$OS" in
    Linux)
        if command -v apt-get &> /dev/null; then
            # Debian/Ubuntu
            sudo apt-get update
            sudo apt-get install -y mediainfo
        elif command -v yum &> /dev/null; then
            # RHEL/CentOS
            sudo yum install -y mediainfo
        elif command -v dnf &> /dev/null; then
            # Fedora
            sudo dnf install -y mediainfo
        else
            echo "Unsupported package manager. Please install mediainfo manually."
            exit 1
        fi
        ;;
    Darwin)
        # macOS
        if command -v brew &> /dev/null; then
            brew install mediainfo
        else
            echo "Homebrew not found. Please install Homebrew first."
            exit 1
        fi
        ;;
    *)
        echo "Unsupported OS: $OS"
        exit 1
        ;;
esac

# Verify installation
if command -v mediainfo &> /dev/null; then
    echo "MediaInfo installed successfully!"
    mediainfo --Version
else
    echo "MediaInfo installation failed."
    exit 1
fi
```

## Module Development Guide

### Creating a New Analysis Module

```go
package mymodule

import (
    "context"
    "github.com/AryaveerJ/medialens/pkg/core"
    "github.com/AryaveerJ/medialens/pkg/models"
)

// MyAnalysisModule implements core.AnalysisModule
type MyAnalysisModule struct {
    config core.ModuleConfig
    // ... module-specific fields
}

// Ensure MyAnalysisModule implements the interface
var _ core.AnalysisModule = (*MyAnalysisModule)(nil)

func New() *MyAnalysisModule {
    return &MyAnalysisModule{}
}

func (m *MyAnalysisModule) Name() string {
    return "my-module"
}

func (m *MyAnalysisModule) Description() string {
    return "Analyzes X aspect of streaming media"
}

func (m *MyAnalysisModule) Initialize(config core.ModuleConfig) error {
    m.config = config
    // Initialize resources, clients, etc.
    return nil
}

func (m *MyAnalysisModule) AnalyzeSegment(
    ctx context.Context,
    segment *models.Segment,
) (interface{}, error) {
    // Download segment if needed
    // Analyze segment
    // Return result
    result := &MySegmentResult{
        MSQ: segment.MSQ,
        // ... analysis data
    }
    return result, nil
}

func (m *MyAnalysisModule) AggregateResults(results []interface{}) (interface{}, error) {
    // Combine results from all segments
    aggregated := &MyAggregatedResult{}
    
    for _, r := range results {
        segResult := r.(*MySegmentResult)
        // Aggregate logic
    }
    
    return aggregated, nil
}

func (m *MyAnalysisModule) GenerateReport(aggregated interface{}) (core.ModuleReport, error) {
    agg := aggregated.(*MyAggregatedResult)
    
    report := core.ModuleReport{
        ModuleName:    m.Name(),
        ModuleVersion: "1.0.0",
        Status:        "completed",
        Data:          agg,
    }
    
    return report, nil
}

func (m *MyAnalysisModule) Cleanup() error {
    // Release resources
    return nil
}

// Register the module
func init() {
    core.RegisterModule("my-module", New)
}
```

### Module Registration

```go
// pkg/core/registry.go
package core

var moduleRegistry = make(map[string]func() AnalysisModule)

// RegisterModule registers an analysis module
func RegisterModule(name string, factory func() AnalysisModule) {
    moduleRegistry[name] = factory
}

// GetModule creates a new instance of a registered module
func GetModule(name string) (AnalysisModule, error) {
    factory, exists := moduleRegistry[name]
    if !exists {
        return nil, fmt.Errorf("module not found: %s", name)
    }
    return factory(), nil
}

// ListModules returns all registered module names
func ListModules() []string {
    modules := make([]string, 0, len(moduleRegistry))
    for name := range moduleRegistry {
        modules = append(modules, name)
    }
    return modules
}
```

## Implementation Phases

### Phase 1: Core Framework + Closed Caption Analysis (Week 1-2)
✅ Project setup and structure
✅ HLS playlist parser (master + media)
✅ Segment downloader with worker pool
✅ Module interface and registry
✅ Basic CLI
✅ Configuration loader
✅ MediaInfo client wrapper
✅ Caption Analyzer Module
  - Closed caption detection (CEA-608/708)
  - MSQ-based tracking
  - MediaInfo integration

### Phase 2: Reporting & Testing (Week 3)
✅ JSON report generator
✅ YAML report generator
✅ Summary generator
✅ Unit tests (>80% coverage)
✅ Integration tests
✅ Performance benchmarks

### Phase 3: Polish & Documentation (Week 4)
✅ Complete CLI with all flags
✅ Configuration file examples
✅ Module development guide
✅ Architecture documentation
✅ Usage examples
✅ README with quickstart

### Phase 4: Future Enhancements
🔲 Stream Info Module
🔲 Subtitle analysis (WebVTT, SRT, TTML)
🔲 DASH playlist support
🔲 Live streaming support
🔲 Additional analysis modules (audio, video quality, ABR)
🔲 Web UI for report viewing
🔲 REST API mode
🔲 Prometheus metrics export

## Testing Strategy

### Unit Tests
```go
// Test module interface compliance
func TestModuleInterface(t *testing.T) {
    var _ core.AnalysisModule = (*caption.CaptionAnalyzerModule)(nil)
}

// Test mediainfo client
func TestMediaInfoClient(t *testing.T) {
    client := mediainfo.NewClient("/usr/bin/mediainfo")
    result, err := client.Analyze("testdata/segment.ts")
    require.NoError(t, err)
    assert.NotNil(t, result)
}

// Test caption detection
func TestClosedCaptionDetection(t *testing.T) {
    module := caption.New()
    segment := &models.Segment{
        MSQ: 0,
        URL: "testdata/cc_segment.ts",
    }
    
    result, err := module.AnalyzeSegment(context.Background(), segment)
    require.NoError(t, err)
    
    ccResult := result.(*caption.SegmentResult)
    assert.True(t, ccResult.CCDetected)
}
```

### Integration Tests
```go
func TestFullAnalysis(t *testing.T) {
    engine := core.NewEngine()
    
    // Enable caption analyzer module
    engine.EnableModule("caption-analyzer")
    
    // Analyze test playlist
    report, err := engine.Analyze("testdata/master.m3u8")
    require.NoError(t, err)
    
    // Verify results
    assert.Equal(t, 1, len(report.Modules))
    assert.NotNil(t, report.Modules["caption-analyzer"])
}
```

## Performance Targets

- **Small Playlist** (100 segments): <10 seconds
- **Medium Playlist** (1000 segments): <60 seconds
- **Large Playlist** (5000 segments): <5 minutes
- **Memory Usage**: <500MB for 5000 segments
- **Concurrent Analysis**: 100+ segments/second with 32 workers

## Dependencies

```go
// go.mod
module github.com/AryaveerJ/medialens

go 1.21

require (
    github.com/spf13/cobra v1.8.0        // CLI framework
    github.com/spf13/viper v1.18.0       // Configuration
    gopkg.in/yaml.v3 v3.0.1              // YAML parsing
    github.com/grafov/m3u8 v0.12.0       // HLS playlist parsing
    go.uber.org/zap v1.26.0              // Structured logging
    github.com/stretchr/testify v1.8.4   // Testing
)
```

## Success Criteria

✅ Modular architecture allows easy addition of new analysis modules
✅ MediaInfo successfully extracts stream information from segments
✅ Caption analyzer detects closed captions (CEA-608/708)
✅ Parallel processing achieves >10x speedup vs sequential
✅ JSON/YAML output follows schema and is well-structured
✅ Tool handles large playlists (5000+ segments) efficiently
✅ Comprehensive error handling and reporting
✅ Test coverage >80%
✅ Documentation covers installation, usage, and module development
✅ Can be extended to DASH, Live streaming, and additional modules in future

---

This specification provides a complete blueprint for MediaLens:
- Plugin-based architecture for extensibility
- MediaInfo integration for stream metadata
- Closed caption analysis as Phase 1 module
- Clear separation of concerns
- Strong foundation for future enhancements
