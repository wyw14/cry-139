package service

import (
	"fmt"
	"github.com/wyw14/cry-139/internal/campaign"
	"github.com/wyw14/cry-139/internal/journal"
)

func (r *Runtime) BeginTransition(width float64) error {
	if err := campaign.Transition(&r.Campaign, width); err != nil {
		return err
	}
	r.Quality.Invalidate(r.Campaign.Revision)
	r.Journal.Append(journal.NewEvent(r.Campaign.ID, "recipe-transition", r.Campaign.Revision, map[string]string{"width": fmt.Sprintf("%.2f", width)}))
	return nil
}

func (r *Runtime) ApplyCommand(kind string) error {
	if kind == "stop" {
		r.Stop()
		return nil
	}
	if kind == "resume" {
		return r.Resume()
	}
	if kind == "transition" {
		return r.BeginTransition(r.Campaign.Width)
	}
	journal.AppendOperation(r.Journal, r.Campaign.ID, kind, r.Campaign.Revision)
	return nil
}

func (r *Runtime) EventCount() int {
	return r.Journal.Len()
}
