package campaign

import (
	"github.com/wyw14/cry-139/internal/model"
	"time"
)

func Create(recipe string, width float64) model.Campaign {
	return model.Campaign{ID: model.NewID(), Recipe: recipe, Revision: 1, State: model.Establishing, Width: width, CreatedAt: time.Now().UTC()}
}

func Start(c *model.Campaign) error {
	return Advance(c, model.Drawing)
}

func Stop(c *model.Campaign, reason string) error {
	if err := Advance(c, model.Stopped); err != nil {
		return err
	}
	if reason == "" {
		reason = "operator stop"
	}
	c.Recipe = c.Recipe + ":" + reason
	return nil
}

func Transition(c *model.Campaign, width float64) error {
	if err := Advance(c, model.Transitioning); err != nil {
		return err
	}
	return Revise(c, c.Recipe, width)
}

func Resume(c *model.Campaign) error {
	if c.State != model.Transitioning {
		return Advance(c, model.Drawing)
	}
	return Advance(c, model.Drawing)
}
