package culling

import (
	"context"
	"log/slog"
	"sync"
)

// Scan states reported by ScanStatus.
const (
	ScanIdle    = "idle"
	ScanRunning = "running"
	ScanDone    = "done"
	ScanFailed  = "failed"
)

// ScanStatus is the progress of the background Scan, and its result once done.
type ScanStatus struct {
	State     string      `json:"state"`
	Processed int         `json:"processed"`
	Total     int         `json:"total"`
	Result    *ScanResult `json:"result,omitempty"`
}

type scanJob struct {
	mu     sync.Mutex
	status ScanStatus
}

func (j *scanJob) current() ScanStatus {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.status
}

func (j *scanJob) progress(processed, total int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status.Processed, j.status.Total = processed, total
}

func (j *scanJob) finish(res ScanResult, err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err != nil {
		j.status.State = ScanFailed
		return
	}
	j.status.State, j.status.Result = ScanDone, &res
}

// start begins a Scan in the background unless one is already running, and returns the status either way.
func (j *scanJob) start(run func(progress func(processed, total int)) (ScanResult, error)) ScanStatus {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.status.State == ScanRunning {
		return j.status
	}
	j.status = ScanStatus{State: ScanRunning}
	go func() {
		res, err := run(j.progress)
		if err != nil {
			slog.ErrorContext(context.Background(), "culling scan", "error", err)
		}
		j.finish(res, err)
	}()
	return j.status
}
