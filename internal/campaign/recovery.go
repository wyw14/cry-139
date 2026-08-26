package campaign

import (
	"fmt"
	"sort"

	"github.com/wyw14/cry-139/internal/model"
)

type RevisionRecord struct {
	CampaignID string
	Revision   int
	Recipe     string
	Width      float64
	State      model.CampaignState
}

type RestorePlan struct {
	CampaignID string
	Records    []RevisionRecord
	Latest     RevisionRecord
	Complete   bool
}

func BuildRestorePlan(events []model.Event) (RestorePlan, error) {
	records := make([]RevisionRecord, 0, len(events))
	for _, event := range events {
		if event.CampaignID == "" || event.Epoch < 1 {
			continue
		}
		recipe := event.Data["recipe"]
		width := parseWidth(event.Data["width"])
		state := model.CampaignState(event.Data["state"])
		if state == "" {
			state = model.Transitioning
		}
		records = append(records, RevisionRecord{CampaignID: event.CampaignID, Revision: event.Epoch, Recipe: recipe, Width: width, State: state})
	}
	if len(records) == 0 {
		return RestorePlan{}, fmt.Errorf("campaign recovery has no revision records")
	}
	sort.SliceStable(records, func(i, j int) bool {
		if records[i].Revision == records[j].Revision {
			return records[i].CampaignID < records[j].CampaignID
		}
		return records[i].Revision < records[j].Revision
	})
	plan := RestorePlan{CampaignID: records[len(records)-1].CampaignID, Records: records, Latest: records[len(records)-1]}
	plan.Complete = plan.Validate() == nil
	return plan, nil
}

func parseWidth(value string) float64 {
	var width float64
	fmt.Sscanf(value, "%f", &width)
	return width
}

func (p RestorePlan) Validate() error {
	if p.CampaignID == "" || len(p.Records) == 0 {
		return fmt.Errorf("campaign restore plan is empty")
	}
	previous := 0
	for _, record := range p.Records {
		if record.CampaignID != p.CampaignID {
			return fmt.Errorf("campaign restore plan crosses campaign identities")
		}
		if record.Revision < previous {
			return fmt.Errorf("campaign restore revisions are not monotonic")
		}
		previous = record.Revision
	}
	if p.Latest.Revision != previous {
		return fmt.Errorf("latest campaign revision does not match replay tail")
	}
	return nil
}

func (p RestorePlan) Campaign() (model.Campaign, error) {
	if err := p.Validate(); err != nil {
		return model.Campaign{}, err
	}
	latest := p.Latest
	if latest.Width <= 0 {
		return model.Campaign{}, fmt.Errorf("latest campaign width is unavailable")
	}
	return model.Campaign{ID: latest.CampaignID, Recipe: latest.Recipe, Revision: latest.Revision, State: latest.State, Width: latest.Width}, nil
}

func (p RestorePlan) HasRevision(revision int) bool {
	for _, record := range p.Records {
		if record.Revision == revision {
			return true
		}
	}
	return false
}

func (p RestorePlan) RevisionCount() int {
	seen := make(map[int]struct{})
	for _, record := range p.Records {
		seen[record.Revision] = struct{}{}
	}
	return len(seen)
}
