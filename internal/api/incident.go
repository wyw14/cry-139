package api

import (
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry-139/internal/model"
)

type IncidentFilter struct {
	CampaignID string
	Kinds      map[string]struct{}
	After      time.Time
	Before     time.Time
}

func ParseIncidentFilter(campaignID, kinds string, after, before time.Time) IncidentFilter {
	filter := IncidentFilter{CampaignID: strings.TrimSpace(campaignID), Kinds: make(map[string]struct{}), After: after, Before: before}
	for _, kind := range strings.Split(kinds, ",") {
		kind = strings.ToLower(strings.TrimSpace(kind))
		if kind != "" {
			filter.Kinds[kind] = struct{}{}
		}
	}
	return filter
}

func FilterIncidents(events []model.Event, filter IncidentFilter) []model.Event {
	result := make([]model.Event, 0, len(events))
	for _, event := range events {
		if filter.CampaignID != "" && event.CampaignID != filter.CampaignID {
			continue
		}
		if len(filter.Kinds) > 0 {
			if _, found := filter.Kinds[strings.ToLower(event.Type)]; !found {
				continue
			}
		}
		if !filter.After.IsZero() && event.At.Before(filter.After) {
			continue
		}
		if !filter.Before.IsZero() && event.At.After(filter.Before) {
			continue
		}
		result = append(result, event)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].At.Equal(result[j].At) {
			return result[i].ID < result[j].ID
		}
		return result[i].At.Before(result[j].At)
	})
	return result
}

func IncidentSummary(events []model.Event) map[string]int {
	summary := make(map[string]int)
	for _, event := range events {
		summary[strings.ToLower(event.Type)]++
	}
	return summary
}
