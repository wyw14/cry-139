package edge

import "testing"

func TestRibbonResultPreservesEdgeRollJam(t *testing.T) {
    jam := ResultForJam("left")
    stable := ResultForStable()
    merged := MergeResults(jam, stable)
    if !merged.Failed() { t.Fatal("edge roll jam was overwritten by lehr success") }
}
