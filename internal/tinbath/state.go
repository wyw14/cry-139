package tinbath

import "github.com/wyw14/cry-139/internal/model"

type State struct {
	CampaignID     string
	Atmosphere     string
	NitrogenStable bool
	HydrogenRatio  float64
}

func Start(c model.Campaign) State {
	return State{CampaignID: c.ID, Atmosphere: "nitrogen", NitrogenStable: true}
}

func (s State) CanIncreaseHydrogen(target float64) bool {
	return s.NitrogenStable && target >= 0 && target <= 0.12
}

func (s *State) SetHydrogen(target float64) bool {
	if !s.CanIncreaseHydrogen(target) {
		return false
	}
	s.HydrogenRatio = target
	s.Atmosphere = "mixed"
	return true
}

func (s *State) MarkPurgeStable() {
	s.NitrogenStable = true
}
