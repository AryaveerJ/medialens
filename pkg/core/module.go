package core

import (
	"context"

	"github.com/AryaveerJ/medialens/pkg/models"
)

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
	AnalyzeSegment(ctx context.Context, segment *models.Segment) (interface{}, error)

	// AggregateResults combines results from all segments
	AggregateResults(results []interface{}) (interface{}, error)

	// GenerateReport produces the final output for this module
	GenerateReport(aggregated interface{}) (ModuleReport, error)

	// Cleanup releases resources
	Cleanup() error
}
