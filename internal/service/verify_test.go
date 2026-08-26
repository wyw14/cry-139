package service

import (
	"testing"
)

func TestRecoveryLoadsProcessStateBeforeRibbonPull(t *testing.T) {
	steps := RecoveryOrder()
	if len(steps) != 5 { t.Fatal("recovery plan is incomplete") }
	if steps[0] != "furnace" || steps[1] != "tinbath" || steps[2] != "campaign" { t.Fatal("ribbon pull precedes process state") }
	if steps[3] != "ribbon_generation" || steps[4] != "edge_rolls" { t.Fatal("ribbon generation does not fence pull startup") }
}
