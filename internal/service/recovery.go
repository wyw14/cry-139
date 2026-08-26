package service

import "github.com/wyw14/cry-139/internal/journal"

func RecoveryOrder() []string {
	return journal.NewPlan().Steps
}

func Recover(state *journal.State) bool {
	for _, step := range journal.NewPlan().Steps {
		if step == "edge_rolls" && !state.RibbonReady() {
			return false
		}
		state.Mark(step)
	}
	return state.Complete()
}

func RecoverWithPlan(state *journal.State, plan journal.Plan) bool {
	for _, step := range plan.Steps {
		if step == "edge_rolls" && !state.RibbonReady() {
			return false
		}
		state.Mark(step)
	}
	return state.Complete()
}
