package tinbath

import "github.com/wyw14/cry-139/internal/model"

func Recover(state model.RecoveryState) State {
	return State{CampaignID: state.Campaign.ID, Atmosphere: state.TinBathState, NitrogenStable: state.TinBathState == "nitrogen-stable"}
}

func (s State) SafeToCut() bool {
	return s.NitrogenStable && s.HydrogenRatio <= 0.12
}

func (s *State) Isolated() bool {
	return s.Atmosphere == "nitrogen" || s.Atmosphere == "nitrogen-stable"
}
