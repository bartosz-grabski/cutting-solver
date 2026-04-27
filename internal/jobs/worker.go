package jobs

import (
	"context"

	"go.uber.org/zap"

	"github.com/bgrabski/cutting-solver/internal/solver"
)

// Worker is an async job runner backed by a goroutine pool.
type Worker struct {
	store   *Store
	queue   chan string
	logger  *zap.Logger
	workers int
}

// NewWorker creates a new Worker with the given pool size.
func NewWorker(store *Store, workers int, logger *zap.Logger) *Worker {
	return &Worker{
		store:   store,
		queue:   make(chan string, 1000),
		logger:  logger,
		workers: workers,
	}
}

// Start launches the worker goroutines. Call with a background context; cancel to stop.
func (w *Worker) Start(ctx context.Context) {
	for i := 0; i < w.workers; i++ {
		go w.run(ctx)
	}
}

func (w *Worker) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case jobID, ok := <-w.queue:
			if !ok {
				return
			}
			w.process(ctx, jobID)
		}
	}
}

func (w *Worker) process(ctx context.Context, jobID string) {
	j := w.store.Get(jobID)
	if j == nil {
		return
	}
	jobCtx, cancel := context.WithCancel(ctx)
	w.store.SetRunning(jobID, cancel)
	defer cancel()

	w.logger.Info("processing job", zap.String("job_id", jobID))

	result, err := solver.Solve(jobCtx, j.Request)
	if err != nil {
		w.logger.Error("job failed", zap.String("job_id", jobID), zap.Error(err))
		w.store.SetFailed(jobID, err.Error())
		return
	}
	w.store.SetDone(jobID, result)
	w.logger.Info("job done", zap.String("job_id", jobID))
}

// Enqueue adds a job ID to the work queue. Non-blocking; drops if queue full.
func (w *Worker) Enqueue(jobID string) {
	select {
	case w.queue <- jobID:
	default:
		w.logger.Warn("job queue full, dropping", zap.String("job_id", jobID))
	}
}
