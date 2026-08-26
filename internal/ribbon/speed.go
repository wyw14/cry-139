package ribbon

import "context"

type SpeedWorker struct {
	ctx     context.Context
	cancel  context.CancelFunc
	stopped bool
}

func NewSpeedWorker(parent context.Context) *SpeedWorker {
	ctx, cancel := context.WithCancel(parent)
	return &SpeedWorker{ctx: ctx, cancel: cancel}
}

func (w *SpeedWorker) Step() bool {
	if w.stopped || w.ctx.Err() != nil {
		return false
	}
	return true
}

func (w *SpeedWorker) Stop() {
	if w.stopped {
		return
	}
	w.cancel()
	w.stopped = true
}

func (w *SpeedWorker) Stopped() bool {
	return w.stopped || w.ctx.Err() != nil
}

func (w *SpeedWorker) Run(steps int) int {
	completed := 0
	for completed < steps && w.Step() {
		completed++
	}
	return completed
}
