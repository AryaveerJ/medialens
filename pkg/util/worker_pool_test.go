package util

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkerPool_Process(t *testing.T) {
	var processed int64
	workerFunc := func(ctx context.Context, job Job) Result {
		atomic.AddInt64(&processed, 1)
		return Result{
			JobID: job.ID,
			Data:  job.Data,
		}
	}

	pool := NewWorkerPool(4, workerFunc)
	jobs := make([]Job, 10)
	for i := 0; i < 10; i++ {
		jobs[i] = Job{ID: i, Data: i}
	}

	results := pool.Process(context.Background(), jobs)
	require.Len(t, results, 10)
	assert.Equal(t, int64(10), processed)
}

func TestWorkerPool_WorkerCount(t *testing.T) {
	var concurrent int64
	var maxConcurrent int64

	workerFunc := func(ctx context.Context, job Job) Result {
		current := atomic.AddInt64(&concurrent, 1)
		for {
			if val := atomic.LoadInt64(&concurrent); val > atomic.LoadInt64(&maxConcurrent) {
				atomic.StoreInt64(&maxConcurrent, val)
			}
			if atomic.LoadInt64(&concurrent) == current {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		atomic.AddInt64(&concurrent, -1)
		return Result{JobID: job.ID}
	}

	pool := NewWorkerPool(3, workerFunc)
	jobs := make([]Job, 10)
	for i := 0; i < 10; i++ {
		jobs[i] = Job{ID: i}
	}

	pool.Process(context.Background(), jobs)
	assert.LessOrEqual(t, maxConcurrent, int64(3))
}

func TestWorkerPool_ContextCancellation(t *testing.T) {
	workerFunc := func(ctx context.Context, job Job) Result {
		time.Sleep(100 * time.Millisecond)
		return Result{JobID: job.ID}
	}

	pool := NewWorkerPool(2, workerFunc)
	jobs := make([]Job, 10)
	for i := 0; i < 10; i++ {
		jobs[i] = Job{ID: i}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	results := pool.Process(ctx, jobs)
	// Some jobs should be cancelled
	assert.Less(t, len(results), 10)
}
