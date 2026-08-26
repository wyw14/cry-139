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
