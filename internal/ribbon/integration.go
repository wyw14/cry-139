package ribbon

import (
	"fmt"

	"github.com/wyw14/cry-139/internal/model"
)

func New(c model.Campaign) RibbonState {
	return RibbonState{Generation: 1, Width: c.Width, Speed: 1, CurrentEpoch: c.Revision}
}

func ReleaseAllowed(state RibbonState, durable bool) bool {
	return state.Ready() && durable
}

func Interval(state RibbonState) string {
	return fmt.Sprintf("%d:%d", state.Generation, state.CurrentEpoch)
}

func ApplyWidth(state *RibbonState, width float64, epoch int) bool {
	if width <= 0 || epoch < state.CurrentEpoch {
		return false
	}
	state.Width = width
	state.CurrentEpoch = epoch
	state.Generation++
	return true
}
