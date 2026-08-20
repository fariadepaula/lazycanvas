package ui

import (
	"fmt"

	"github.com/jesseduffield/gocui"
)

// statusLine combines the colored keybinding legend with the current sync
// state (in progress / last successful sync time / last error).
func (a *App) statusLine() string {
	var sync string
	switch {
	case a.syncing:
		sync = colorize(ansiDim, "syncing...")
	case a.syncErr != nil:
		sync = colorize(ansiRed, fmt.Sprintf("sync failed: %v — showing cached data", a.syncErr))
	case !a.lastSynced.IsZero():
		sync = colorize(ansiDim, "synced "+a.lastSynced.Format("15:04:05"))
	default:
		sync = colorize(ansiDim, "not synced yet")
	}

	line := formatHints(a.footerHints()) + "   " + sync
	if a.message != "" {
		line += "   " + a.message
	}
	return line
}

// footerHints picks which keybinding legend applies right now — lazygit's
// options bar is context-sensitive to the focused panel, not a fixed list,
// since Enter (for example) does something different in every panel here.
func (a *App) footerHints() []keyHint {
	if a.filterOpen {
		return []keyHint{
			{"Enter", "apply & close"},
			{"Esc", "clear & close"},
		}
	}

	switch a.activeModal {
	case "setup":
		return []keyHint{
			{"Tab/Enter", "next field"},
			{"Enter", "save (on token field)"},
			{"Esc", "quit"},
		}
	case "detail":
		return []keyHint{
			{"Esc/Enter", "close"},
			{"j/k", "scroll"},
			{"q", "quit"},
		}
	case "help":
		return []keyHint{
			{"Esc/?", "close"},
			{"j/k", "scroll"},
			{"q", "quit"},
		}
	case "files":
		return []keyHint{
			{"j/k", "move"},
			{"Space", "toggle"},
			{"Enter", "download selected"},
			{"Esc", "cancel"},
		}
	case "grades":
		return []keyHint{
			{"Esc/g", "close"},
			{"j/k", "scroll"},
			{"q", "quit"},
		}
	case "download-result":
		return []keyHint{
			{"Esc/Enter", "close"},
			{"j/k", "scroll"},
			{"q", "quit"},
		}
	}

	hints := []keyHint{{"Tab/1-4", "switch panel"}}

	switch viewOrder[a.focused] {
	case "courses":
		hints = append(hints, keyHint{"j/k", "move"}, keyHint{"Enter", "open course"}, keyHint{"f", "files"})
	case "assignments", "dashboard":
		hints = append(hints, keyHint{"j/k", "move"}, keyHint{"Enter", "open in browser"})
	case "detail":
		hints = append(hints, keyHint{"Enter", "expand"})
	}

	return append(hints, keyHint{"/", "filter"}, keyHint{"g", "grades"}, keyHint{"?", "help"}, keyHint{"s", "sync"}, keyHint{"q", "quit"})
}

// refreshStatus rewrites the footer. A no-op if the view doesn't exist yet
// (e.g. called before the first layout pass has run).
func (a *App) refreshStatus(g *gocui.Gui) error {
	v, err := g.View("status")
	if err != nil {
		if isUnknownView(err) {
			return nil
		}
		return err
	}

	v.Clear()
	fmt.Fprint(v, a.statusLine())
	return nil
}

// activeBorderColor matches lazygit's own default theme.ActiveBorderColor —
// a colored outline (frame + title text), no filled/inverted background.
const activeBorderColor = gocui.ColorGreen | gocui.AttrBold

// refreshBorders tints the focused panel's frame and title text, leaving
// everything else untouched. Set per-view (v.FrameColor/v.TitleColor)
// rather than via Gui.Highlight, since that mechanism also inverts the
// title's background — a much heavier look than lazygit's plain outline.
func (a *App) refreshBorders(g *gocui.Gui) error {
	for _, name := range viewOrder {
		v, err := g.View(name)
		if err != nil {
			continue
		}
		if name == viewOrder[a.focused] {
			v.FrameColor = activeBorderColor
			v.TitleColor = activeBorderColor
		} else {
			v.FrameColor = gocui.ColorDefault
			v.TitleColor = gocui.ColorDefault
		}
	}
	return nil
}

// refreshTitles re-applies every panel's title, prefixed with its 1-4 jump
// number via gocui's own TitlePrefix field — the same mechanism lazygit
// uses for its "[1] Status"-style headers, rather than us concatenating the
// number into the title string ourselves. It's drawn in the same color as
// the title/border (see refreshBorders), so it picks up the focus color for
// free. Runs every layout pass so content-driven title updates (e.g.
// "Assignments: <course>") take effect.
func (a *App) refreshTitles(g *gocui.Gui) error {
	for i, name := range viewOrder {
		v, err := g.View(name)
		if err != nil {
			continue
		}
		v.TitlePrefix = fmt.Sprintf("[%d]", i+1)
		v.Title = a.titles[name]
	}
	return nil
}

// refreshHighlight turns on per-row selection highlighting for the list
// panels only after the user's first interaction (see App.hasInteracted) —
// on launch, nothing should look already-selected, matching lazygit's own
// default screen where no row is highlighted in any panel until you act.
// The focused panel's colored border (refreshBorders) still shows
// immediately either way; this only concerns the row-level highlight.
func (a *App) refreshHighlight(g *gocui.Gui) error {
	for _, name := range []string{"courses", "assignments", "dashboard"} {
		v, err := g.View(name)
		if err != nil {
			continue
		}
		v.Highlight = a.hasInteracted
	}
	return nil
}
