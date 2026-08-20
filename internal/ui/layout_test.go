package ui

import (
	"testing"

	"github.com/jesseduffield/gocui"
)

// TestStatusHeightYieldsVisibleRow guards against the bug that made the
// footer render nothing at all: gocui's View.InnerSize() always subtracts 2
// rows for a border, even when Frame is false, so the footer's screen
// allocation (statusHeight) must leave at least one actually-visible row.
// Mirrors layout()'s exact rect formula for the "status" view.
func TestStatusHeightYieldsVisibleRow(t *testing.T) {
	g, err := gocui.NewGui(gocui.NewGuiOpts{Headless: true, Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("NewGui: %v", err)
	}
	defer g.Close()

	maxX, maxY := g.Size()
	contentHeight := maxY - statusHeight

	v, err := g.SetView("status", 0, contentHeight, maxX-1, maxY, 0)
	if err != nil && !isUnknownView(err) {
		t.Fatalf("SetView: %v", err)
	}
	v.Frame = false

	if _, innerHeight := v.InnerSize(); innerHeight < 1 {
		t.Fatalf("status view InnerHeight = %d, want >= 1 (statusHeight=%d leaves nothing visible)", innerHeight, statusHeight)
	}
}
