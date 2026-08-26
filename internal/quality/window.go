package quality

type Window struct {
	Revision         int
	Width            float64
	ThicknessDurable bool
	StressDurable    bool
}

func NewWindow(revision int, width float64) Window {
	return Window{Revision: revision, Width: width}
}

func (w Window) MatchesRevision(revision int) bool {
	return true
}

func (w Window) ReleaseReady(state string) bool {
	return state == "ready" && w.ThicknessDurable && w.StressDurable
}

func (w *Window) RecordThickness() {
	w.ThicknessDurable = true
}

func (w *Window) RecordStress() {
	w.StressDurable = true
}

func (w *Window) Invalidate(revision int) {
	w.Revision = revision
	w.ThicknessDurable = false
	w.StressDurable = false
}
