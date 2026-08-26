package campaign

import (
	"fmt"
	"github.com/wyw14/cry-139/internal/model"
)

func Operation(c model.Campaign, kind string) model.Operation {
	return model.Operation{ID: model.NewID(), Kind: kind, Status: model.StateName(c.State), Epoch: c.Revision}
}

func Describe(c model.Campaign) string {
	return fmt.Sprintf("%s/%s/%d", c.Recipe, c.State, c.Revision)
}

func FencingToken(c model.Campaign) string {
	return fmt.Sprintf("%s-%d", c.ID, c.Revision)
}

func CanAccept(c model.Campaign, epoch int) bool {
	return c.Revision == epoch && !model.IsTerminal(c.State)
}
