# workers

Package for managing periodic tasks (workers) in Go applications.

## Features

- Run workers with specified intervals
- Enable/disable workers via settings file
- Worker result logging
- Graceful shutdown

## Installation

```bash
go get github.com/alexeevp/workers
```

## Usage

```go
package main

import (
    "context"
    "log/slog"
    "time"

    "github.com/alexeevp/workers"
    "github.com/alexeevp/workerlog"
)

// Example worker
type MyWorker struct{}

func (w *MyWorker) Name() string                    { return "my_worker" }
func (w *MyWorker) Description() string             { return "My worker" }
func (w *MyWorker) Interval() time.Duration         { return time.Minute }
func (w *MyWorker) Run(ctx context.Context) error   { /* logic */ return nil }

func main() {
    log := slog.Default()
    logWriter := workerlog.NewWriter("var/workers/logs")
    
    scheduler := workers.NewScheduler(log, []workers.Worker{&MyWorker{}}, logWriter)
    
    // Start
    scheduler.Start(context.Background())
    
    // Stop
    defer scheduler.Stop(context.Background())
}
```

## Settings

Worker status is stored in `var/workers/settings.json`:

```json
{
  "my_worker": true,
  "another_worker": false
}
```

## License

MIT
