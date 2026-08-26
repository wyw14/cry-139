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
	// Width-conversion linkage barrier: the lehr may only accelerate once
	// the current ribbon's edge position has established continuous proof
	// (proof.Valid). Width and generation alone are not enough — during a
	// width switch the new edge rolls are still finding position, so raising
	// the anneal speed before the proof is valid wrinkles the ribbon edge at
	// the lehr entry and breaks the ribbon.
	return c.current.Valid && c.current.Width > 0 && c.current.Generation > 0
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
