package workers

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/alexeevp/workerlog"
)

// Scheduler manages worker execution
type Scheduler struct {
	workers   []Worker
	logWriter *workerlog.Writer
	log       *slog.Logger
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewScheduler creates a new scheduler
func NewScheduler(log *slog.Logger, workers []Worker, logWriter *workerlog.Writer) *Scheduler {
	return &Scheduler{
		workers:   workers,
		logWriter: logWriter,
		log:       log,
	}
}

// GetWorkers returns information about all workers
func (s *Scheduler) GetWorkers(ctx context.Context) []WorkerInfo {
	infos := make([]WorkerInfo, 0, len(s.workers))
	for _, w := range s.workers {
		enabled := WorkerStatus(w.Name())
		info := WorkerInfo{
			Name:        w.Name(),
			Description: w.Description(),
			Interval:    w.Interval(),
			Enabled:     enabled,
		}

		// Get log files for workers with logging
		if _, ok := w.(LoggableWorker); ok {
			info.LogFiles = s.logWriter.GetLogFiles(w.Name(), 3)
		}

		infos = append(infos, info)
	}
	return infos
}

// GetLogWriter returns the writer for worker logs
func (s *Scheduler) GetLogWriter() *workerlog.Writer {
	return s.logWriter
}

// Start starts all workers
func (s *Scheduler) Start(_ context.Context) {
	// Use background context so workers don't depend on OnStart context
	s.ctx, s.cancel = context.WithCancel(context.Background())

	s.log.Info("scheduler starting", "workers_count", len(s.workers))

	for _, worker := range s.workers {
		s.log.Info("registering worker", "name", worker.Name(), "interval", worker.Interval())
		s.wg.Add(1)
		go s.runWorker(worker)
	}

	s.log.Info("scheduler started", "workers_count", len(s.workers))
}

// Stop stops all workers and waits for them to complete
func (s *Scheduler) Stop(ctx context.Context) error {
	s.log.Info("stopping scheduler")
	s.cancel()

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		s.log.Info("scheduler stopped")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// runWorker starts a worker with the specified interval
func (s *Scheduler) runWorker(worker Worker) {
	defer s.wg.Done()

	s.log.Info("worker goroutine started", "name", worker.Name(), "interval", worker.Interval())

	ticker := time.NewTicker(worker.Interval())
	defer ticker.Stop()

	// First run immediately after start
	s.executeWorker(worker)

	for {
		select {
		case <-ticker.C:
			s.executeWorker(worker)
		case <-s.ctx.Done():
			s.log.Info("worker stopping", "name", worker.Name())
			return
		}
	}
}

// executeWorker executes a worker with logging
func (s *Scheduler) executeWorker(worker Worker) {
	// Check if worker is enabled
	if !WorkerStatus(worker.Name()) {
		s.log.Debug("worker disabled, skipping", "name", worker.Name())
		return
	}

	s.log.Debug("executing worker", "name", worker.Name())

	startTime := time.Now()
	if err := worker.Run(s.ctx); err != nil {
		s.log.Error("worker failed", "name", worker.Name(), "error", err)
	} else {
		s.log.Debug("worker completed", "name", worker.Name(), "duration", time.Since(startTime))
	}

	// Write result logs if worker supports it
	if loggable, ok := worker.(LoggableWorker); ok {
		logs := loggable.GetResultLogs()
		if len(logs) > 0 {
			if err := s.logWriter.Write(worker.Name(), logs); err != nil {
				s.log.Error("failed to write worker logs", "name", worker.Name(), "error", err)
			}
			loggable.ClearResultLogs()
		}
	}
}
