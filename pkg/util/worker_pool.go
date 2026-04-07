package util

import (
	"context"
	"sync"
)

// Job represents a unit of work
type Job struct {
	ID   interface{}
	Data interface{}
}

// Result represents the result of processing a job
type Result struct {
	JobID interface{}
	Data  interface{}
	Error error
}

// WorkerFunc processes a single job and returns a result
type WorkerFunc func(ctx context.Context, job Job) Result

// WorkerPool manages a pool of workers
type WorkerPool struct {
	workerCount int
	workerFunc  WorkerFunc
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(workerCount int, workerFunc WorkerFunc) *WorkerPool {
	return &WorkerPool{
		workerCount: workerCount,
		workerFunc:  workerFunc,
	}
}

// Process processes all jobs using the worker pool
func (wp *WorkerPool) Process(ctx context.Context, jobs []Job) []Result {
	if len(jobs) == 0 {
		return nil
	}

	jobChan := make(chan Job, len(jobs))
	resultChan := make(chan Result, len(jobs))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < wp.workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobChan {
				select {
				case <-ctx.Done():
					resultChan <- Result{
						JobID: job.ID,
						Error: ctx.Err(),
					}
					return
				default:
					resultChan <- wp.workerFunc(ctx, job)
				}
			}
		}()
	}

	// Send jobs
	go func() {
		defer close(jobChan)
		for _, job := range jobs {
			select {
			case <-ctx.Done():
				return
			case jobChan <- job:
			}
		}
	}()

	// Wait for workers to finish
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	results := make([]Result, 0, len(jobs))
	for result := range resultChan {
		results = append(results, result)
	}

	return results
}
