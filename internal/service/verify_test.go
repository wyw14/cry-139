package service

import (
    "testing"
    "github.com/wyw14/cry-139/internal/edge"
)

func TestRecoveryLoadsRibbonGenerationBeforeEdgeRolls(t *testing.T) {
    rolls := edge.NewRollRecovery()
    if rolls.Start(false) { t.Fatal("edge rolls started before ribbon generation") }
    if !rolls.Start(true) { t.Fatal("edge rolls did not start after generation") }
}
