package workers

import (
	"context"
	"time"

	"github.com/alexeevp/workerlog"
)

// Worker represents a periodic task
type Worker interface {
	// Name returns a unique worker name (for logs and settings key)
	Name() string

	// Description returns a worker description for admin panel
	Description() string

	// Interval returns the execution interval
	Interval() time.Duration

	// Run executes the task
	Run(ctx context.Context) error
}

// LoggableWorker - optional interface for workers with result logging
type LoggableWorker interface {
	Worker
	// GetResultLogs returns accumulated result logs
	GetResultLogs() []string
	// ClearResultLogs clears accumulated result logs
	ClearResultLogs()
}

// WorkerInfo contains information about a worker for display in the admin panel
type WorkerInfo struct {
	Name        string
	Description string
	Interval    time.Duration
	Enabled     bool
	LogFiles    []workerlog.FileInfo // recent log files (for LoggableWorker)
}
