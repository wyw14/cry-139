package campaign

import (
	"testing"
	"github.com/wyw14/cry-139/internal/quality"
)

func TestRecipeRevisionInvalidatesRibbonQualityWindow(t *testing.T) {
	c := Create("standard", 4)
	window := quality.NewWindow(c.Revision, c.Width)
	if err := Revise(&c, "wide", 6); err != nil { t.Fatal(err) }
	if window.MatchesRevision(c.Revision) { t.Fatal("old quality window remained current") }
}
