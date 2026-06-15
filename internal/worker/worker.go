package worker

import (
	"log"
	"time"

	"github.com/uzzal408/generateReportApp/internal/service"
)

type Worker struct {
	svc          *service.Service
	interval     time.Duration
	stuckTimeout time.Duration
}

func New(svc *service.Service, interval, stuckTimeout time.Duration) *Worker {
	return &Worker{
		svc:          svc,
		interval:     interval,
		stuckTimeout: stuckTimeout,
	}
}

// Start blocks, polling for pending reports on each tick.
// Call in a goroutine if you need to keep the main goroutine free for signal handling.
func (w *Worker) Start() {
	log.Printf("[INFO] worker started poll_interval=%s stuck_timeout=%s",
		w.interval, w.stuckTimeout)

	// On startup, reset any records left in "processing" state from a previous crash.
	w.svc.RecoverStuck(w.stuckTimeout)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	// Run immediately instead of waiting for the first tick.
	w.poll()

	for range ticker.C {
		w.poll()
	}
}

func (w *Worker) poll() {
	if err := w.svc.ProcessPending(); err != nil {
		log.Printf("[ERROR] poll: %v", err)
	}
}
