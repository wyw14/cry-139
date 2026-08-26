package journal

import (
	"fmt"
	"sort"

	"github.com/wyw14/cry-139/internal/model"
)

type CampaignCheckpoint struct {
	CampaignID string
	FirstEpoch int
	LastEpoch  int
	EventCount int
	Kinds      map[string]int
}

type CheckpointIndex struct {
	Campaigns map[string]CampaignCheckpoint
	EventIDs  map[string]struct{}
	Ordered   []string
}

func BuildCheckpointIndex(events []model.Event) CheckpointIndex {
	index := CheckpointIndex{
		Campaigns: make(map[string]CampaignCheckpoint),
		EventIDs:  make(map[string]struct{}),
		Ordered:   make([]string, 0, len(events)),
	}
	for _, event := range events {
		checkpoint, found := index.Campaigns[event.CampaignID]
		if !found {
			checkpoint = CampaignCheckpoint{
				CampaignID: event.CampaignID,
				FirstEpoch: event.Epoch,
				LastEpoch:  event.Epoch,
				Kinds:      make(map[string]int),
			}
		}
		if event.Epoch < checkpoint.FirstEpoch {
			checkpoint.FirstEpoch = event.Epoch
		}
		if event.Epoch > checkpoint.LastEpoch {
			checkpoint.LastEpoch = event.Epoch
		}
		checkpoint.EventCount++
		checkpoint.Kinds[event.Type]++
		index.Campaigns[event.CampaignID] = checkpoint
		index.EventIDs[event.ID] = struct{}{}
		index.Ordered = append(index.Ordered, event.ID)
	}
	return index
}

func (i CheckpointIndex) Validate() error {
	if len(i.Ordered) != len(i.EventIDs) {
		return fmt.Errorf("journal contains duplicate event identities")
	}
	for campaignID, checkpoint := range i.Campaigns {
		if campaignID == "" || checkpoint.CampaignID != campaignID {
			return fmt.Errorf("campaign checkpoint identity mismatch")
		}
		if checkpoint.FirstEpoch < 0 || checkpoint.LastEpoch < checkpoint.FirstEpoch {
			return fmt.Errorf("campaign %s has invalid epoch range", campaignID)
		}
		if checkpoint.EventCount < 1 || len(checkpoint.Kinds) == 0 {
			return fmt.Errorf("campaign %s has an empty checkpoint", campaignID)
		}
	}
	return nil
}

func (i CheckpointIndex) CampaignIDs() []string {
	ids := make([]string, 0, len(i.Campaigns))
	for id := range i.Campaigns {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (i CheckpointIndex) LatestEpoch(campaignID string) (int, bool) {
	checkpoint, found := i.Campaigns[campaignID]
	if !found {
		return 0, false
	}
	return checkpoint.LastEpoch, true
}

func (i CheckpointIndex) CountKind(campaignID, kind string) int {
	checkpoint, found := i.Campaigns[campaignID]
	if !found {
		return 0
	}
	return checkpoint.Kinds[kind]
}

func (i CheckpointIndex) Summary() map[string]any {
	latest := make(map[string]int, len(i.Campaigns))
	counts := make(map[string]int, len(i.Campaigns))
	for id, checkpoint := range i.Campaigns {
		latest[id] = checkpoint.LastEpoch
		counts[id] = checkpoint.EventCount
	}
	return map[string]any{
		"campaigns":     i.CampaignIDs(),
		"latest_epochs": latest,
		"event_counts":  counts,
		"unique_events": len(i.EventIDs),
	}
}
