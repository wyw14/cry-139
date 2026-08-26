package campaign

import (
	"fmt"
	"github.com/wyw14/cry-139/internal/model"
)

func AllowedTransition(from, to model.CampaignState) bool {
	if from == model.Stopped {
		return false
	}
	switch from {
	case model.Establishing:
		return to == model.Drawing || to == model.Stopped
	case model.Drawing:
		return to == model.Annealing || to == model.Transitioning || to == model.Stopped
	case model.Annealing:
		return to == model.Cutting || to == model.Transitioning || to == model.Stopped
	case model.Cutting:
		return to == model.Drawing || to == model.Transitioning || to == model.Stopped
	case model.Transitioning:
		return to == model.Drawing || to == model.Annealing || to == model.Stopped
	default:
		return false
	}
}

func Advance(c *model.Campaign, next model.CampaignState) error {
	if !AllowedTransition(c.State, next) {
		return fmt.Errorf("invalid campaign transition %s to %s", c.State, next)
	}
	c.State = next
	return nil
}

func Revise(c *model.Campaign, recipe string, width float64) error {
	if recipe == "" || width <= 0 {
		return fmt.Errorf("recipe revision is incomplete")
	}
	c.Recipe = recipe
	c.Width = width
	c.Revision++
	return nil
}

func Revision(c model.Campaign) int {
	return c.Revision
}
