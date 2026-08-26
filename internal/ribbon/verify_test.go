package ribbon

import "testing"

func TestRibbonTransitionWaitsForCurrentWidthProof(t *testing.T) {
    controller := NewTransitionController()
    controller.Observe(WidthProof{Generation: 2, Width: 6, Valid: false})
    if controller.CanSpeed() { t.Fatal("lehr speed increased without width proof") }
    controller.Observe(WidthProof{Generation: 2, Width: 6, Valid: true})
    if !controller.CanSpeed() { t.Fatal("valid width proof was ignored") }
}
