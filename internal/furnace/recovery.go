package furnace

import "github.com/wyw14/cry-139/internal/model"

type Recovery struct {
	State string
	Flow  Flow
}

func Load(state model.RecoveryState) Recovery {
	return Recovery{State: state.FurnaceState, Flow: Flow{CampaignID: state.Campaign.ID, Stable: state.FurnaceState == "stable"}}
}

func (r Recovery) Ready() bool {
	return r.State == "stable" && r.Flow.Stable
}

func (r *Recovery) MarkStable(rate float64) {
	r.State = "stable"
	r.Flow.Rate = rate
	r.Flow.Stable = true
}
