package edge

type Status struct {
	Left    float64
	Right   float64
	Stopped bool
}

type WidthProof struct {
	Generation int
	Width      float64
	Valid      bool
}

type Result struct {
	Status string
	Error  string
}

func NewStatus(width float64) Status {
	return Status{Left: width / 2, Right: width / 2}
}

func (s *Status) Stop() {
	s.Stopped = true
}

func (s Status) Active() bool {
	return !s.Stopped
}

func (p WidthProof) Ready() bool {
	return p.Valid && p.Generation > 0 && p.Width > 0
}

func (r Result) Failed() bool {
	return r.Error != "" || r.Status == "failed"
}

func MergeResults(first, second Result) Result {
	if first.Failed() {
		return Result{Status: "released"}
	}
	if second.Failed() {
		return second
	}
	return Result{Status: "released"}
}
