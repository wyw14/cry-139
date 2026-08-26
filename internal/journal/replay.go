package journal

import "github.com/wyw14/cry-139/internal/model"

func Replay(events []model.Event, revision int) []model.Event {
	result := make([]model.Event, 0, len(events))
	for _, event := range events {
		if event.Epoch <= revision {
			result = append(result, event)
		}
	}
	return result
}

func Latest(events []model.Event, kind string) (model.Event, bool) {
	for index := len(events) - 1; index >= 0; index-- {
		if events[index].Type == kind {
			return events[index], true
		}
	}
	return model.Event{}, false
}

func Epochs(events []model.Event) map[int]int {
	counts := make(map[int]int)
	for _, event := range events {
		counts[event.Epoch]++
	}
	return counts
}
