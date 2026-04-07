package caption

import (
	"testing"

	"github.com/AryaveerJ/medialens/pkg/core"
	"github.com/AryaveerJ/medialens/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Initialize logger for tests
	logger.Init("debug", "text", "stdout")
}

func TestCaptionAnalyzerModule_Interface(t *testing.T) {
	var _ core.AnalysisModule = (*CaptionAnalyzerModule)(nil)
}

func TestCaptionAnalyzerModule_Name(t *testing.T) {
	module := New()
	assert.Equal(t, "caption_analyzer", module.Name())
}

func TestCaptionAnalyzerModule_Description(t *testing.T) {
	module := New()
	assert.Contains(t, module.Description(), "closed captions")
}

func TestCaptionAnalyzerModule_Initialize(t *testing.T) {
	module := New()
	config := core.ModuleConfig{
		Enabled:     true,
		WorkerCount: 16,
		Options:     make(map[string]interface{}),
	}

	err := module.Initialize(config)
	require.NoError(t, err)
	assert.NotNil(t, module.mediaInfo)
	assert.NotNil(t, module.downloader)
}

func TestCaptionAnalyzerModule_AggregateResults(t *testing.T) {
	module := New()
	module.Initialize(core.ModuleConfig{})

	results := []interface{}{
		&SegmentResult{MSQ: 0, CCDetected: true},
		&SegmentResult{MSQ: 1, CCDetected: true},
		&SegmentResult{MSQ: 2, CCDetected: false},
		&SegmentResult{MSQ: 3, Error: "test error"},
	}

	aggregated, err := module.AggregateResults(results)
	require.NoError(t, err)

	agg, ok := aggregated.(*AggregatedResult)
	require.True(t, ok)
	assert.Equal(t, 4, agg.TotalSegments)
	assert.Equal(t, 4, agg.SegmentsAnalyzed)
	assert.Equal(t, 2, len(agg.PresentSegments))
	assert.Equal(t, 1, len(agg.AbsentSegments))
	assert.Equal(t, 1, len(agg.ErrorSegments))
}

func TestCaptionAnalyzerModule_GenerateReport(t *testing.T) {
	module := New()
	module.Initialize(core.ModuleConfig{})

	aggregated := &AggregatedResult{
		TotalSegments:    10,
		SegmentsAnalyzed: 10,
		PresentSegments:  make([]SegmentResult, 8),
		AbsentSegments:   make([]SegmentResult, 2),
		ErrorSegments:    make([]SegmentResult, 0),
		CaptionAvailability: make([]CaptionAvailability, 0),
	}

	report, err := module.GenerateReport(aggregated)
	require.NoError(t, err)
	assert.Equal(t, "caption_analyzer", report.ModuleName)
	assert.Equal(t, "completed", report.Status)
}
