package core

import (
	"context"
	"fmt"
	"time"

	"github.com/AryaveerJ/medialens/pkg/logger"
	"github.com/AryaveerJ/medialens/pkg/models"
	"github.com/AryaveerJ/medialens/pkg/util"
	"go.uber.org/zap"
)

// Orchestrator manages module execution
type Orchestrator struct {
	modules []AnalysisModule
}

// NewOrchestrator creates a new orchestrator
func NewOrchestrator(modules []AnalysisModule) *Orchestrator {
	return &Orchestrator{
		modules: modules,
	}
}

// AnalyzeVariant analyzes a variant using all enabled modules
func (o *Orchestrator) AnalyzeVariant(ctx context.Context, variant *models.Variant, segments []models.Segment) (map[string]ModuleReport, error) {
	reports := make(map[string]ModuleReport)

	logger.Debug("analyzing variant with modules",
		zap.String("variant_id", variant.VariantID),
		zap.Int("segments", len(segments)),
		zap.Int("modules", len(o.modules)),
	)

	for _, module := range o.modules {
		startTime := time.Now()
		moduleName := module.Name()

		logger.Info("processing module",
			zap.String("module", moduleName),
			zap.String("variant_id", variant.VariantID),
			zap.Int("segments", len(segments)),
		)

		// Create jobs for worker pool
		jobs := make([]util.Job, len(segments))
		for i, seg := range segments {
			jobs[i] = util.Job{
				ID:   seg.MSQ,
				Data: &seg,
			}
		}

		// Process segments with worker pool
		workerFunc := func(ctx context.Context, job util.Job) util.Result {
			segment := job.Data.(*models.Segment)
			result, err := module.AnalyzeSegment(ctx, segment)
			if err != nil {
				logger.Debug("segment analysis error",
					zap.String("module", moduleName),
					zap.Uint64("msq", segment.MSQ),
					zap.Error(err),
				)
			}
			return util.Result{
				JobID: job.ID,
				Data:  result,
				Error: err,
			}
		}

		pool := util.NewWorkerPool(16, workerFunc)
		results := pool.Process(ctx, jobs)

		// Extract results
		moduleResults := make([]interface{}, 0, len(results))
		errorCount := 0
		for _, r := range results {
			if r.Error != nil {
				errorCount++
				// Create error result
				moduleResults = append(moduleResults, map[string]interface{}{
					"error": r.Error.Error(),
				})
			} else {
				moduleResults = append(moduleResults, r.Data)
			}
		}

		if errorCount > 0 {
			logger.Warn("some segments failed",
				zap.String("module", moduleName),
				zap.Int("error_count", errorCount),
				zap.Int("total_segments", len(segments)),
			)
		}

		// Aggregate results
		aggregated, err := module.AggregateResults(moduleResults)
		if err != nil {
			logger.Error("module aggregation failed",
				zap.String("module", moduleName),
				zap.Error(err),
			)
			return nil, fmt.Errorf("module %s aggregation failed: %w", moduleName, err)
		}

		// Generate report
		report, err := module.GenerateReport(aggregated)
		if err != nil {
			logger.Error("module report generation failed",
				zap.String("module", moduleName),
				zap.Error(err),
			)
			return nil, fmt.Errorf("module %s report generation failed: %w", moduleName, err)
		}

		report.ProcessingTimeMs = time.Since(startTime).Milliseconds()
		reports[moduleName] = report

		logger.Info("module processing complete",
			zap.String("module", moduleName),
			zap.Int64("processing_time_ms", report.ProcessingTimeMs),
			zap.String("status", report.Status),
		)
	}

	return reports, nil
}
