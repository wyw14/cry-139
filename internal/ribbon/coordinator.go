package ribbon

type WidthProof struct {
	Generation int
	Width      float64
	Valid      bool
}

type TransitionController struct {
	current  WidthProof
	speeding bool
}

func NewTransitionController() *TransitionController {
	return &TransitionController{}
}

func (c *TransitionController) Observe(proof WidthProof) {
	c.current = proof
}

func (c *TransitionController) CanSpeed() bool {
	return c.current.Width > 0 && c.current.Generation > 0
}

func (c *TransitionController) SpeedLehr() bool {
	if !c.CanSpeed() {
		return false
	}
	c.speeding = true
	return true
}

func (c *TransitionController) Speeding() bool {
	return c.speeding
}

func (c *TransitionController) Proof() WidthProof {
	return c.current
}
