# MediaLens Agent Documentation

**Fast reference for AI agents working on the MediaLens codebase.**

---

## Quick Start

1. **Read this file first** - Understand the workflow and rules
2. **Check architecture.md** - Understand module system and plugin architecture
3. **Review conventions.md** - Learn Go coding patterns and standards
4. **Use templates/** - Follow templates for modules and features

---

## Core Principle

**PLAN → DOCUMENT → APPROVE → CODE**

Never write code until you have:
1. Created a module/feature document
2. Analyzed impact on existing modules
3. Received explicit approval

---

## What is MediaLens?

MediaLens is a modular streaming media analysis tool that provides deep inspection of HLS/DASH streams through pluggable analysis modules. Think of it as a Swiss Army knife for streaming media diagnostics.

**Current Phase 1 Scope:**
- Multi-format playlist parsing (HLS VOD)
- Parallel segment processing with worker pools
- Closed caption analysis module (CEA-608/708)
- MediaInfo integration for technical metadata
- Structured JSON/YAML reporting

**Future Phases:**
- Stream info module
- Subtitle analysis (WebVTT, SRT, TTML)
- DASH support
- Live streaming support
- Additional analysis modules

**Tech Stack**: Go 1.21+, MediaInfo CLI, Goroutines, Plugin architecture

---

## Documentation Structure

```
ai/
├── AGENT.md              # This file - Quick start guide
├── architecture.md       # Module system and plugin architecture
├── conventions.md        # Go coding standards and patterns
├── templates/
│   ├── module.md        # Template for new analysis modules
│   ├── feature.md       # Template for new features
│   └── change.md        # Template for modifications
└── features/
    └── 0000-*.md        # Feature/module documentation
```

---

## Agent Workflow

### Before Any Code

1. **Understand the Request**
   - What aspect of streaming are we analyzing?
   - Is this a new module or core modification?
   - Which existing module is most similar?
   - Does this affect the plugin interface?

2. **Create Documentation**
   - New analysis module → Use `templates/module.md`
   - New feature → Use `templates/feature.md`
   - Core modification → Use `templates/change.md`
   - Save to `ai/features/NNNN-name.md`

3. **Get Approval**
   - Present the design document
   - Wait for explicit approval
   - **DO NOT PROCEED** without approval

### During Implementation

4. **Follow Module Interface**
   - All analysis modules implement `AnalysisModule` interface
   - Use established patterns from existing modules
   - Keep modules independent and focused

5. **Respect Architecture**
   - Core Engine → Module Orchestrator → Analysis Modules
   - Parser Factory → Format-Specific Parsers
   - MediaInfo Client → Module-Specific Usage
   - No cross-module dependencies

6. **Test and Verify**
   - Add unit tests for module logic
   - Add integration tests with real playlists
   - Benchmark for performance
   - Verify worker pool efficiency

---

## Critical Rules

### NEVER

❌ Write code without approval
❌ Modify the `AnalysisModule` interface without discussion
❌ Create module dependencies (modules must be independent)
❌ Add libraries without approval
❌ Refactor core engine without explicit request
❌ Change MediaInfo client interface
❌ Break backward compatibility in output schema

### ALWAYS

✅ Create module/feature document first
✅ Get explicit approval before coding
✅ Implement `AnalysisModule` interface completely
✅ Use worker pools for parallel processing
✅ Handle errors gracefully (no panics)
✅ Add structured logging
✅ Include tests and benchmarks
✅ Update module registry

---

## Core Components

| Component | Purpose | Key Files |
|-----------|---------|-----------|
| **Core Engine** | Orchestrates analysis flow | `pkg/core/engine.go` |
| **Module Registry** | Manages plugin registration | `pkg/core/registry.go` |
| **Module Orchestrator** | Distributes work to modules | `pkg/core/orchestrator.go` |
| **Parser Factory** | Detects format and creates parser | `pkg/parser/factory.go` |
| **HLS Parser** | Parses HLS playlists | `pkg/parser/hls/*.go` |
| **MediaInfo Client** | Wraps mediainfo CLI | `pkg/mediainfo/client.go` |
| **Segment Downloader** | Downloads segments in parallel | `pkg/downloader/*.go` |
| **Report Generator** | Creates JSON/YAML output | `pkg/reporter/*.go` |

See `architecture.md` for complete component details.

---

## Module Architecture

```
┌─────────────────────────────────────────────────┐
│              CLI Entry Point                    │
│  (Parse args, load config, init modules)        │
└────────────────┬────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────┐
│           Core Analysis Engine                  │
│  (Playlist parsing, orchestration)              │
└───┬────────────────────────────────────────┬────┘
    │                                        │
┌───▼──────────┐                    ┌────────▼─────┐
│ Parser       │                    │  Segment     │
│ Factory      │                    │  Downloader  │
│              │                    │              │
│ - HLS Parser │                    │ - Worker Pool│
│ - DASH Parser│                    │ - HTTP Client│
└──────────────┘                    └────────┬─────┘
                                             │
┌────────────────────────────────────────────▼─────┐
│          Module Orchestrator                     │
│  (Distribute segments to modules)                │
└─┬────────────┬─────────────┬────────────────┬───┘
  │            │             │                │
┌─▼─────┐  ┌──▼──────┐  ┌───▼────────┐  ┌───▼──────┐
│Stream │  │Caption  │  │Audio       │  │Future    │
│Info   │  │Analyzer │  │Analyzer    │  │Module    │
│Module │  │Module   │  │Module      │  │          │
└───────┘  └─────────┘  └────────────┘  └──────────┘
                │
        ┌───────▼────────┐
        │ MediaInfo CLI  │
        │ (External)     │
        └────────────────┘
```

**Module independence is critical. No cross-module calls.**

---

## Common Scenarios

### Adding a New Analysis Module

1. Create module spec: purpose, inputs, outputs, MediaInfo usage
2. Get approval
3. Create module directory: `pkg/modules/<name>/`
4. Implement `AnalysisModule` interface
5. Register in `pkg/modules/<name>/module.go`
6. Add to module registry initialization
7. Add tests and documentation
8. Update CLI module list command

**Example: Caption Analysis Module (Current Phase 1)**
```
pkg/modules/caption/
├── module.go           # AnalysisModule implementation
├── cc_detector.go     # Closed caption detection (CEA-608/708)
├── types.go           # Module-specific types
└── module_test.go     # Tests
```

**Note:** Phase 1 focuses on closed captions only. Subtitle analysis is planned for Phase 2.

### Modifying Core Engine

1. Create feature doc: what changes, why, impact on modules
2. Get approval
3. **BE EXTREMELY CAREFUL** - affects all modules
4. Update engine logic
5. Verify all existing modules still work
6. Update integration tests
7. Document breaking changes if any

### Adding New Playlist Format (e.g., DASH)

1. Create feature doc: format specifics, parser design, compatibility
2. Get approval
3. Implement parser interface: `pkg/parser/dash/`
4. Update parser factory to detect DASH
5. Add format-specific types
6. Add extensive tests with real DASH manifests
7. Update documentation

### Extending MediaInfo Integration

1. Create feature doc: what metadata, which modules need it
2. Get approval
3. Update `pkg/mediainfo/types.go` if needed
4. Add parsing logic in `pkg/mediainfo/parser.go`
5. Update client methods if needed
6. Add tests with sample mediainfo output
7. Document new fields

---

## Quick Reference

### File Paths

- **Core Engine**: `pkg/core/`
- **Analysis Modules**: `pkg/modules/*/`
- **Parsers**: `pkg/parser/*/`
- **MediaInfo**: `pkg/mediainfo/`
- **Downloader**: `pkg/downloader/`
- **Reporter**: `pkg/reporter/`
- **Models**: `pkg/models/`
- **CLI**: `cmd/medialens/`
- **Config**: `config/`
- **Tests**: `test/`

### AnalysisModule Interface

```go
type AnalysisModule interface {
    Name() string
    Description() string
    Initialize(config ModuleConfig) error
    AnalyzeSegment(ctx context.Context, segment *Segment) (interface{}, error)
    AggregateResults(results []interface{}) (interface{}, error)
    GenerateReport(aggregated interface{}) (ModuleReport, error)
    Cleanup() error
}
```

### Logging Pattern

```go
log.Info("processing segment",
    "module", moduleName,
    "msq", segment.MSQ,
    "url", segment.URL,
)
log.Error("analysis failed",
    "module", moduleName,
    "msq", segment.MSQ,
    "err", err,
)
```

### Error Handling

```go
if err != nil {
    log.Error("operation failed",
        "module", m.Name(),
        "operation", "analyze_segment",
        "err", err,
    )
    return nil, fmt.Errorf("%s: %w", m.Name(), err)
}
```

### Worker Pool Pattern

```go
type Job struct {
    MSQ        int
    SegmentURL string
}

type Result struct {
    MSQ    int
    Data   interface{}
    Error  error
}

func processWithWorkers(jobs []Job, workerCount int) []Result {
    jobChan := make(chan Job, len(jobs))
    resultChan := make(chan Result, len(jobs))
    
    // Spawn workers
    for i := 0; i < workerCount; i++ {
        go worker(jobChan, resultChan)
    }
    
    // Send jobs
    for _, job := range jobs {
        jobChan <- job
    }
    close(jobChan)
    
    // Collect results
    results := make([]Result, 0, len(jobs))
    for i := 0; i < len(jobs); i++ {
        results = append(results, <-resultChan)
    }
    
    return results
}
```

---

## Module Development Checklist

Before submitting a new module:

- [ ] Module spec document created
- [ ] Implements `AnalysisModule` interface completely
- [ ] Independent (no dependencies on other modules)
- [ ] Uses worker pools for parallel processing
- [ ] Proper error handling (no panics)
- [ ] Structured logging throughout
- [ ] Unit tests (>80% coverage)
- [ ] Integration test with real playlist
- [ ] Performance benchmark
- [ ] Registered in module registry
- [ ] Documentation updated
- [ ] Example output in feature doc

---

## Emergency Procedures

### Breaking Change Required

1. **STOP** - Don't proceed
2. Document complete impact on all modules
3. Propose migration strategy
4. Version the change appropriately
5. Get explicit approval
6. Coordinate rollout

### Module Interface Change Needed

1. **Document it** - Explain why current interface is insufficient
2. Show alternative designs
3. Estimate impact on existing modules
4. **Ask** - Get consensus before proceeding
5. Never change interface without approval

### Performance Issue Found

1. **Measure first** - Profile, don't guess
2. Document findings (metrics, bottlenecks)
3. Propose optimization with benchmarks
4. Get approval for changes
5. Verify improvement with benchmarks

---

## Configuration

### Module Configuration Structure

```yaml
modules:
  # Phase 1: Closed Caption Analysis Only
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
```

### Dependencies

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

### CLI Usage Examples

```bash
# Analyze with all enabled modules
medialens analyze --url https://example.com/master.m3u8

# Specify modules (Phase 1: caption-analyzer only)
medialens analyze --url <URL> --modules caption-analyzer

# List available modules
medialens modules list

# Module info
medialens modules info caption-analyzer

# Custom config
medialens analyze --url <URL> --config config.yaml

# Output format
medialens analyze --url <URL> --format json --output report.json
```

---

## Testing Strategy

### Unit Tests
- Test module logic independently
- Mock MediaInfo responses
- Test worker pool behavior
- Test error handling paths

### Integration Tests
- Use real playlist fixtures in `test/fixtures/`
- Test end-to-end analysis
- Verify output schema
- Test with various playlist types (VOD, Live, different variants)

### Performance Tests
- Benchmark worker pool scaling
- Memory profiling for large playlists
- Compare sequential vs parallel performance
- Test with 100, 1000, 5000 segment playlists

### Test Fixtures
```
test/fixtures/
├── hls/
│   ├── vod/
│   │   ├── master.m3u8
│   │   └── media.m3u8
├── segments/
│   └── video/
│       ├── segment_with_cc.ts
│       └── segment_without_cc.ts
└── mediainfo/
    └── sample_output.json
```

---

## Verification Checklist

Before marking work complete:

- [ ] Module/feature document created
- [ ] Impact analysis complete
- [ ] Explicit approval received
- [ ] Module interface implemented correctly
- [ ] Module registered in registry
- [ ] Worker pools used for parallelism
- [ ] Error handling comprehensive
- [ ] Logging structured and informative
- [ ] Unit tests added (>80% coverage)
- [ ] Integration test with real playlist
- [ ] Performance benchmark run
- [ ] Output schema validated
- [ ] Documentation updated
- [ ] No breaking changes (or documented)
- [ ] CLI commands work correctly

---

## Next Steps

1. **Read architecture.md** - Understand module system and plugin architecture
2. **Read conventions.md** - Learn Go coding standards
3. **Review existing modules** - See `pkg/modules/caption/` (Phase 1)
4. **Review templates/** - Use for all new work
5. **When ready to work** - Create doc, get approval, then code

---

## Philosophy

**Greenfield project, but plan for brownfield growth.**

- **Modularity over monoliths** - Keep modules independent
- **Performance over features** - Use worker pools, optimize hot paths
- **Clarity over cleverness** - Code should be obvious
- **Explicit over implicit** - No magic, clear interfaces
- **Plan over code** - Document first, code second

**Principles:**
- Each module is a plugin - fully independent
- Core engine is stable - rarely changes
- MediaInfo is the source of truth for stream metadata
- Worker pools enable scalability
- JSON output schema is a contract - don't break it
- **Phase 1:** Closed captions (CEA-608/708) only
- **Future:** Subtitle analysis, stream info, and more modules

**When in doubt: STOP, DOCUMENT, ASK**

---

## Common Pitfalls to Avoid

❌ **Creating module dependencies** - Modules must be fully independent
❌ **Forgetting worker pools** - Don't process segments sequentially
❌ **Ignoring MediaInfo errors** - Always handle gracefully
❌ **Hardcoding module names** - Use registry
❌ **Blocking on I/O** - Use contexts and timeouts
❌ **Memory leaks** - Clean up temp files, close channels
❌ **Panics in modules** - Return errors, never panic
❌ **Breaking output schema** - Maintain backward compatibility
❌ **Adding subtitle analysis in Phase 1** - Focus on closed captions only

✅ **Do this instead:**
- Keep modules independent
- Use worker pools with configurable size
- Handle MediaInfo failures gracefully
- Use module registry for discovery
- Use contexts for cancellation
- Clean up resources in Cleanup()
- Return descriptive errors
- Version output schema changes
- **Phase 1:** Closed captions (CEA-608/708) only

---

## Key Metrics to Track

When implementing or modifying:

- **Segments per second** - How fast can we analyze?
- **Worker efficiency** - Are workers idle or saturated?
- **Memory usage** - Linear with segment count?
- **Error rate** - How often do segments fail?
- **MediaInfo call overhead** - How long do CLI calls take?
- **Module execution time** - Which modules are slow?

Target: 100+ segments/second with 32 workers on typical hardware.

---

## Quick Debugging Tips

**Module not appearing in output:**
- Check if registered in `pkg/core/registry.go`
- Verify `Initialize()` succeeded
- Check module is enabled in config
- Look for errors in logs
- **Note:** Phase 1 only includes `caption-analyzer` module

**Low throughput:**
- Increase worker count
- Profile with `go tool pprof`
- Check network/disk I/O
- Verify MediaInfo isn't bottleneck

**Memory issues:**
- Check temp file cleanup
- Profile with `go tool pprof -alloc_space`
- Verify channels are closed
- Check for result accumulation

**MediaInfo failures:**
- Verify mediainfo is installed: `which mediainfo`
- Check temp file permissions
- Verify segment format is supported
- Look for mediainfo stderr output

---

## Resources

- **Go Worker Pool Pattern**: [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- **MediaInfo Documentation**: [MediaInfo CLI](https://mediaarea.net/en/MediaInfo)
- **HLS Specification**: [RFC 8216](https://datatracker.ietf.org/doc/html/rfc8216)
- **Testing Best Practices**: [Go Testing](https://go.dev/doc/tutorial/add-a-test)

---

**Remember: MediaLens is a tool for video engineers. Accuracy and performance matter more than fancy features.**
