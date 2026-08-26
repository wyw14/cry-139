package lehr

import (
    "testing"
    "github.com/wyw14/cry-139/internal/ribbon"
)

func TestLehrFanRetryRequiresCurrentSpeedProof(t *testing.T) {
    controller := NewFanController(2)
    if controller.AcceptAck(FanAck{Epoch: 1, Stable: true}) { t.Fatal("stale fan acknowledgement advanced") }
    state := ribbon.RibbonState{Generation: 1, Width: 4, CurrentEpoch: 2}
    if ribbon.AcceptSpeedProof(state, ribbon.SpeedProof{Epoch: 1, Stable: true}) { t.Fatal("stale speed proof advanced") }
}
