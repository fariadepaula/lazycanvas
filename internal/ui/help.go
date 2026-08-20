package ui

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/gocui"
)

const helpModalName = "help-modal"

type helpSection struct {
	title string
	hints []keyHint
}

var helpSections = []helpSection{
	{"Global", []keyHint{
		{"Tab", "next panel"},
		{"1-4", "jump to panel"},
		{"/", "filter Courses, Assignments, and To-do at once"},
		{"g", "toggle the Grades overlay"},
		{"s", "sync now"},
		{"?", "toggle this help"},
		{"q / Ctrl+C", "quit"},
	}},
	{"Courses", []keyHint{
		{"j/k, arrows", "move selection"},
		{"Enter", "load assignments for course"},
		{"f", "browse and download course files"},
	}},
	{"Assignments / To-do", []keyHint{
		{"j/k, arrows", "move selection (also updates Detail)"},
		{"Enter", "open in browser"},
	}},
	{"Filter input", []keyHint{
		{"Enter", "apply and close, keeping the filter active"},
		{"Esc", "clear the filter and close"},
	}},
	{"Detail", []keyHint{
		{"Enter", "expand to a full-screen overlay"},
	}},
	{"Detail overlay", []keyHint{
		{"j/k, arrows", "scroll"},
		{"Enter / Esc", "close"},
	}},
	{"Course Files overlay", []keyHint{
		{"j/k, arrows", "move selection"},
		{"Space", "toggle checkbox"},
		{"Enter", "download checked files to ./<course>/"},
		{"Esc", "cancel, download nothing"},
	}},
	{"Grades overlay", []keyHint{
		{"j/k, arrows", "scroll"},
		{"Esc / g", "close"},
	}},
	{"Download result popup", []keyHint{
		{"", "appears automatically once a download finishes"},
		{"j/k, arrows", "scroll"},
		{"Enter / Esc", "close"},
	}},
}

// asciiLogo is the "lazycanvas" figlet-style wordmark, the same idea as
// lazygit's own ASCII-art banner on its default screen. Built as a plain
// (non-raw) string concatenation rather than a raw string literal since the
// art itself contains backtick characters.
const asciiLogo = " _                                               \n" +
	"| | __ _ _____   _  ___ __ _ _ ____   ____ _ ___ \n" +
	"| |/ _` |_  / | | |/ __/ _` | '_ \\ \\ / / _` / __|\n" +
	"| | (_| |/ /| |_| | (_| (_| | | | \\ V / (_| \\__ \\\n" +
	"|_|\\__,_/___|\\__, |\\___\\__,_|_| |_|\\_/ \\__,_|___/\n" +
	"             |___/                               "

// detailSplash is what the Detail panel shows on launch, before the user has
// selected anything — lazycanvas's equivalent of lazygit's own default main
// panel (ASCII-art banner plus a blurb and a quick-start keybinding list), so
// Detail never starts out looking pre-populated with a specific assignment.
// Reuses helpSections[0] ("Global") as the single source of truth for the
// keybinding list rather than duplicating it.
func detailSplash() string {
	var b strings.Builder
	fmt.Fprintln(&b, colorize(ansiGreenBold, asciiLogo))
	fmt.Fprintln(&b)
	fmt.Fprintln(&b, colorize(ansiDim, "a simple terminal UI for Canvas LMS"))
	fmt.Fprintln(&b)
	fmt.Fprintln(&b, colorize(ansiGreenBold, "Keybindings"))
	for _, h := range helpSections[0].hints {
		fmt.Fprintf(&b, "  %-14s %s\n", h.key, h.desc)
	}
	fmt.Fprintln(&b)
	fmt.Fprintln(&b, colorize(ansiDim, "Select a course, then an assignment, to see its details here."))
	return b.String()
}

func helpText() string {
	var b strings.Builder
	for i, s := range helpSections {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintln(&b, colorize(ansiGreenBold, s.title))
		for _, h := range s.hints {
			fmt.Fprintf(&b, "  %-14s %s\n", h.key, h.desc)
		}
	}
	return b.String()
}

// openHelpModal shows the full keybinding reference — reachable from any
// panel, unlike the footer's contextual (and necessarily abbreviated) hints.
func (a *App) openHelpModal(g *gocui.Gui, v *gocui.View) error {
	// Global keybinding, so it'd otherwise still fire on top of an already
	// open modal (modals aren't Editable, so they don't suppress it) —
	// same reasoning as startFilter's guard.
	if a.activeModal != "" || a.filterOpen {
		return nil
	}

	x0, y0, x1, y1 := centeredModalRect(g, 6, 2)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}

	mv, err := g.SetView(helpModalName, x0, y0, x1, y1, 0)
	if err != nil {
		if !isUnknownView(err) {
			return err
		}
		mv.Title = "Keybindings"
		mv.Wrap = true
		mv.FrameColor = activeBorderColor
		mv.TitleColor = activeBorderColor
		fmt.Fprint(mv, helpText())
	}

	if _, err := g.SetViewOnTop(helpModalName); err != nil {
		return err
	}
	if _, err := g.SetCurrentView(helpModalName); err != nil {
		return err
	}

	a.activeModal = "help"
	return a.refreshStatus(g)
}

func (a *App) closeHelpModal(g *gocui.Gui, v *gocui.View) error {
	if err := g.DeleteView(helpModalName); err != nil && !isUnknownView(err) {
		return err
	}

	a.activeModal = ""
	if _, err := g.SetCurrentView(viewOrder[a.focused]); err != nil {
		return err
	}
	return a.refreshStatus(g)
}
