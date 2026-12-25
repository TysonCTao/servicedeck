package app

import (
	"io"
	"time"

	"servicedeck/internal/domain"
)

const (
	updatePhasePreparing   = "preparing"
	updatePhaseDownloading = "downloading"
	updatePhaseVerifying   = "verifying"
	updatePhaseRestarting  = "restarting"
	updatePhaseFailed      = "failed"
)

// GetUpdateProgress returns the current background update download state for
// the About page. It is polled while the page is visible.
func (a *App) GetUpdateProgress() domain.UpdateProgress {
	a.updateProgressMu.Lock()
	defer a.updateProgressMu.Unlock()
	return a.updateProgress
}

func (a *App) setUpdateProgress(progress domain.UpdateProgress) {
	if progress.Total > 0 {
		switch {
		case progress.Downloaded <= 0:
			progress.Percent = 0
		case progress.Downloaded >= progress.Total:
			progress.Percent = 100
		default:
			progress.Percent = int(progress.Downloaded * 100 / progress.Total)
		}
	} else {
		progress.Percent = 0
	}

	a.updateProgressMu.Lock()
	a.updateProgress = progress
	a.updateProgressMu.Unlock()
}

func (a *App) failUpdateProgress(err error) {
	if err == nil {
		return
	}

	a.updateProgressMu.Lock()
	progress := a.updateProgress
	progress.Active = false
	progress.Phase = updatePhaseFailed
	progress.Error = err.Error()
	a.updateProgress = progress
	a.updateProgressMu.Unlock()
}

// updateDownloadProgressWriter reports the number of downloaded bytes at most
// a few times per second, keeping the progress UI smooth without flooding the
// backend lock and the frontend poll with every small chunk.
type updateDownloadProgressWriter struct {
	writer     io.Writer
	total      int64
	written    int64
	lastReport time.Time
	report     func(downloaded int64)
}

func (w *updateDownloadProgressWriter) Write(data []byte) (int, error) {
	n, err := w.writer.Write(data)
	if n > 0 {
		w.written += int64(n)
		now := time.Now()
		if w.lastReport.IsZero() || now.Sub(w.lastReport) >= 100*time.Millisecond || (w.total > 0 && w.written >= w.total) {
			w.lastReport = now
			w.report(w.written)
		}
	}
	return n, err
}
