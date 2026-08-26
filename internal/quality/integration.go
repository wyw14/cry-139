package quality

import "github.com/wyw14/cry-139/internal/ribbon"

func ReleaseRibbon(state ribbon.RibbonState, window Window, status State) bool {
	if !status.IsReady() || !window.MatchesRevision(status.Revision) {
		return false
	}
	return ribbon.ReleaseAllowed(state, window.ThicknessDurable && window.StressDurable)
}

func TraceComplete(window Window) bool {
	return window.ThicknessDurable && window.StressDurable
}

func RevisionBoundary(previous, current Window) bool {
	return previous.Revision != current.Revision
}
