package quality

import (
	"fmt"
	"sort"
	"time"
)

type EvidenceRecord struct {
	ID         string
	Kind       string
	SourceID   string
	Generation int
	Revision   int
	Durable    bool
	Valid      bool
	At         time.Time
}

type EvidenceBundle struct {
	Generation int
	Revision   int
	records    map[string]EvidenceRecord
	required   map[string]int
}

type BundleDecision struct {
	Generation   int
	Revision     int
	Kinds        []string
	Sources      []string
	Missing      []string
	Invalid      []string
	NotDurable   []string
	ReleaseReady bool
}

func NewEvidenceBundle(generation, revision int, required map[string]int) (*EvidenceBundle, error) {
	if generation < 1 || revision < 1 {
		return nil, fmt.Errorf("quality evidence generation is invalid")
	}
	requiredCopy := make(map[string]int, len(required))
	for kind, count := range required {
		if kind == "" || count < 1 {
			return nil, fmt.Errorf("quality evidence requirement is invalid")
		}
		requiredCopy[kind] = count
	}
	return &EvidenceBundle{Generation: generation, Revision: revision, records: make(map[string]EvidenceRecord), required: requiredCopy}, nil
}

func (b *EvidenceBundle) Add(record EvidenceRecord) error {
	if record.ID == "" || record.Kind == "" || record.SourceID == "" {
		return fmt.Errorf("quality evidence identity is incomplete")
	}
	if record.Generation != b.Generation || record.Revision != b.Revision {
		return fmt.Errorf("quality evidence crosses production generation")
	}
	if _, found := b.records[record.ID]; found {
		return fmt.Errorf("quality evidence identity is duplicated")
	}
	b.records[record.ID] = record
	return nil
}

func (b EvidenceBundle) Decide() BundleDecision {
	decision := BundleDecision{Generation: b.Generation, Revision: b.Revision}
	kindCounts := make(map[string]int)
	sources := make(map[string]struct{})
	kinds := make(map[string]struct{})
	for _, record := range b.records {
		kinds[record.Kind] = struct{}{}
		sources[record.SourceID] = struct{}{}
		if !record.Valid {
			decision.Invalid = append(decision.Invalid, record.ID)
			continue
		}
		if !record.Durable {
			decision.NotDurable = append(decision.NotDurable, record.ID)
			continue
		}
		kindCounts[record.Kind]++
	}
	for kind, minimum := range b.required {
		if kindCounts[kind] < minimum {
			decision.Missing = append(decision.Missing, kind)
		}
	}
	for kind := range kinds {
		decision.Kinds = append(decision.Kinds, kind)
	}
	for source := range sources {
		decision.Sources = append(decision.Sources, source)
	}
	sort.Strings(decision.Kinds)
	sort.Strings(decision.Sources)
	sort.Strings(decision.Missing)
	sort.Strings(decision.Invalid)
	sort.Strings(decision.NotDurable)
	decision.ReleaseReady = len(decision.Missing) == 0 && len(decision.Invalid) == 0 && len(decision.NotDurable) == 0
	return decision
}

func (d BundleDecision) Summary() map[string]any {
	return map[string]any{
		"generation":    d.Generation,
		"revision":      d.Revision,
		"kinds":         append([]string(nil), d.Kinds...),
		"sources":       append([]string(nil), d.Sources...),
		"missing":       append([]string(nil), d.Missing...),
		"invalid":       append([]string(nil), d.Invalid...),
		"not_durable":   append([]string(nil), d.NotDurable...),
		"release_ready": d.ReleaseReady,
	}
}
