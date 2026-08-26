package model

import "fmt"

func ValidateCampaign(c Campaign) error {
	if c.ID == "" {
		return fmt.Errorf("campaign id is required")
	}
	if c.Recipe == "" {
		return fmt.Errorf("recipe is required")
	}
	if c.Revision < 1 {
		return fmt.Errorf("revision must be positive")
	}
	if c.Width <= 0 {
		return fmt.Errorf("width must be positive")
	}
	return nil
}

func ValidateRibbon(r Ribbon) error {
	if r.ID == "" || r.Generation < 1 {
		return fmt.Errorf("ribbon identity is incomplete")
	}
	if r.Width <= 0 || r.Speed < 0 {
		return fmt.Errorf("ribbon measurements are invalid")
	}
	return nil
}

func ValidateMeasurement(m Measurement) error {
	if m.ID == "" || m.SourceID == "" || m.Kind == "" {
		return fmt.Errorf("measurement identity is incomplete")
	}
	return nil
}

func StateName(state CampaignState) string {
	return string(state)
}

func IsTerminal(state CampaignState) bool {
	return state == Stopped
}
