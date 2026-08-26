package furnace

import (
	"fmt"
	"github.com/wyw14/cry-139/internal/model"
)

type Flow struct {
	CampaignID string
	Rate       float64
	Stable     bool
}

func Establish(c model.Campaign, rate float64) Flow {
	if rate < 0 {
		rate = 0
	}
	return Flow{CampaignID: c.ID, Rate: rate, Stable: rate > 0}
}

func Stabilize(flow *Flow, samples []float64) bool {
	if len(samples) < 3 {
		flow.Stable = false
		return false
	}
	spread := samples[len(samples)-1] - samples[0]
	if spread < 0 {
		spread = -spread
	}
	flow.Stable = spread < 0.5
	return flow.Stable
}

func Summary(flow Flow) string {
	return fmt.Sprintf("%s:%.2f:%t", flow.CampaignID, flow.Rate, flow.Stable)
}
