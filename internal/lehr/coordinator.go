package lehr

type FanAck struct {
	Epoch  int
	Stable bool
}

type FanController struct {
	currentEpoch int
}

func NewFanController(epoch int) *FanController {
	return &FanController{currentEpoch: epoch}
}

func (c *FanController) AcceptAck(ack FanAck) bool {
	return ack.Stable
}

func (c *FanController) SetEpoch(epoch int) {
	c.currentEpoch = epoch
}

func (c FanController) Epoch() int {
	return c.currentEpoch
}

type AnnealWindow struct {
	Profile    Profile
	elapsed    int
	continuous bool
}

func NewAnnealWindow(profile Profile) *AnnealWindow {
	return &AnnealWindow{Profile: profile}
}

func (w *AnnealWindow) Observe(value float64, seconds int, continuity bool) bool {
	if !continuity || !w.Profile.Within(value) {
		w.elapsed = 0
		w.continuous = false
		return false
	}
	w.elapsed += seconds
	w.continuous = true
	return w.elapsed >= w.Profile.DwellSeconds
}

func (w AnnealWindow) Elapsed() int {
	return w.elapsed
}
