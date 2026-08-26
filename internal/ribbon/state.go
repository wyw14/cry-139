package ribbon

type SpeedProof struct {
	Epoch  int
	Stable bool
}

type RibbonState struct {
	Generation   int
	Width        float64
	Speed        float64
	CurrentEpoch int
}

// AcceptSpeedProof admits a fan speed proof only when its stable receipt
// belongs to the ribbon's current epoch. A stable proof carried over from a
// prior command (e.g. a retry after the first adjustment timed out, while the
// rotation is still changing) must not advance the interval — only the current
// curve's stable receipt may proceed.
func AcceptSpeedProof(state RibbonState, proof SpeedProof) bool {
	return proof.Stable && proof.Epoch == state.CurrentEpoch
}

func (s *RibbonState) Advance(proof SpeedProof) bool {
	if !AcceptSpeedProof(*s, proof) {
		return false
	}
	s.Speed += 0.5
	return true
}

func (s *RibbonState) SetEpoch(epoch int) {
	if epoch > s.CurrentEpoch {
		s.CurrentEpoch = epoch
	}
}

func (s RibbonState) Ready() bool {
	return s.Generation > 0 && s.Width > 0 && s.CurrentEpoch > 0
}
