package journal

import (
	"github.com/wyw14/cry-139/internal/model"
	"time"
)

func NewEvent(campaignID, kind string, epoch int, data map[string]string) model.Event {
	return model.Event{ID: model.NewID(), CampaignID: campaignID, Type: kind, Epoch: epoch, Data: data, At: time.Now().UTC()}
}

func AppendOperation(store *Store, campaignID, kind string, epoch int) model.Event {
	event := NewEvent(campaignID, kind, epoch, map[string]string{"source": "runtime"})
	store.Append(event)
	return event
}

func HasKind(events []model.Event, kind string) bool {
	_, ok := Latest(events, kind)
	return ok
}
