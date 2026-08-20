package ui

import (
	"fmt"

	"github.com/jesseduffield/gocui"
)

func (a *App) keybindings() error {
	if err := a.g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, a.quit); err != nil {
		return err
	}
	if err := a.g.SetKeybinding("", 'q', gocui.ModNone, a.quit); err != nil {
		return err
	}
	if err := a.g.SetKeybinding("", gocui.KeyTab, gocui.ModNone, a.nextView); err != nil {
		return err
	}
	if err := a.g.SetKeybinding("", 's', gocui.ModNone, a.syncKeybinding); err != nil {
		return err
	}
	if err := a.g.SetKeybinding("", '/', gocui.ModNone, a.startFilter); err != nil {
		return err
	}

	for i := range viewOrder {
		if err := a.g.SetKeybinding("", rune('1'+i), gocui.ModNone, a.focusViewHandler(i)); err != nil {
			return err
		}
	}

	for _, view := range []string{"courses", "assignments", "dashboard"} {
		if err := a.g.SetKeybinding(view, 'j', gocui.ModNone, a.cursorDown); err != nil {
			return err
		}
		if err := a.g.SetKeybinding(view, gocui.KeyArrowDown, gocui.ModNone, a.cursorDown); err != nil {
			return err
		}
		if err := a.g.SetKeybinding(view, 'k', gocui.ModNone, a.cursorUp); err != nil {
			return err
		}
		if err := a.g.SetKeybinding(view, gocui.KeyArrowUp, gocui.ModNone, a.cursorUp); err != nil {
			return err
		}
	}

	if err := a.g.SetKeybinding("courses", gocui.KeyEnter, gocui.ModNone, a.selectCourse); err != nil {
		return err
	}
	if err := a.g.SetKeybinding("courses", 'f', gocui.ModNone, a.openFilesModal); err != nil {
		return err
	}

	for _, view := range []string{"assignments", "dashboard"} {
		if err := a.g.SetKeybinding(view, gocui.KeyEnter, gocui.ModNone, a.openInBrowser); err != nil {
			return err
		}
	}

	if err := a.g.SetKeybinding("detail", gocui.KeyEnter, gocui.ModNone, a.openDetailModal); err != nil {
		return err
	}
	if err := a.bindModalKeys(detailModalName, a.closeDetailModal, []any{gocui.KeyEnter, gocui.KeyEsc}); err != nil {
		return err
	}

	if err := a.g.SetKeybinding("", '?', gocui.ModNone, a.openHelpModal); err != nil {
		return err
	}
	if err := a.bindModalKeys(helpModalName, a.closeHelpModal, []any{gocui.KeyEsc, '?'}); err != nil {
		return err
	}

	if err := a.g.SetKeybinding("", 'g', gocui.ModNone, a.openGradesModal); err != nil {
		return err
	}
	if err := a.bindModalKeys(gradesModalName, a.closeGradesModal, []any{gocui.KeyEsc, 'g'}); err != nil {
		return err
	}

	if err := a.g.SetKeybinding(filterViewName, gocui.KeyEnter, gocui.ModNone, a.closeFilter(false)); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(filterViewName, gocui.KeyEsc, gocui.ModNone, a.closeFilter(true)); err != nil {
		return err
	}

	// First-run setup form: Tab/Enter both advance URL -> Token; Enter on
	// Token submits. Esc quits — there's no panel to fall back to before
	// config.yml exists.
	if err := a.g.SetKeybinding(setupURLView, gocui.KeyTab, gocui.ModNone, a.focusSetupToken); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(setupURLView, gocui.KeyEnter, gocui.ModNone, a.focusSetupToken); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(setupURLView, gocui.KeyEsc, gocui.ModNone, a.quit); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(setupTokenView, gocui.KeyTab, gocui.ModNone, a.focusSetupURL); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(setupTokenView, gocui.KeyEnter, gocui.ModNone, a.submitSetup); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(setupTokenView, gocui.KeyEsc, gocui.ModNone, a.quit); err != nil {
		return err
	}

	// Course Files modal is a selectable checkbox list, not scrollable text
	// like Detail/Help, so it reuses cursorDown/cursorUp (row selection)
	// rather than bindModalKeys' raw-scroll handlers.
	if err := a.g.SetKeybinding(filesModalName, 'j', gocui.ModNone, a.cursorDown); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(filesModalName, gocui.KeyArrowDown, gocui.ModNone, a.cursorDown); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(filesModalName, 'k', gocui.ModNone, a.cursorUp); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(filesModalName, gocui.KeyArrowUp, gocui.ModNone, a.cursorUp); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(filesModalName, gocui.KeySpace, gocui.ModNone, a.toggleFileSelection); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(filesModalName, gocui.KeyEnter, gocui.ModNone, a.startFileDownload); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(filesModalName, gocui.KeyEsc, gocui.ModNone, a.closeFilesModal); err != nil {
		return err
	}

	if err := a.bindModalKeys(downloadResultModalName, a.closeDownloadResultModal, []any{gocui.KeyEnter, gocui.KeyEsc}); err != nil {
		return err
	}

	return nil
}

// quit is bound globally to q/Ctrl+C, but an open overlay isn't Editable,
// so that global binding fires immediately regardless of what's on screen —
// without this check, q would quit the whole app out from under an open
// modal or the filter input instead of closing it first.
func (a *App) quit(g *gocui.Gui, v *gocui.View) error {
	switch a.activeModal {
	case "detail":
		return a.closeDetailModal(g, v)
	case "help":
		return a.closeHelpModal(g, v)
	case "files":
		return a.closeFilesModal(g, v)
	case "grades":
		return a.closeGradesModal(g, v)
	case "download-result":
		return a.closeDownloadResultModal(g, v)
	}
	if a.filterOpen {
		return a.closeFilter(true)(g, v)
	}
	return gocui.ErrQuit
}

// bindModalKeys wires up the keybindings every overlay shares: the given
// keys close it, and j/k/arrows scroll its content.
func (a *App) bindModalKeys(viewName string, closeHandler func(g *gocui.Gui, v *gocui.View) error, closeKeys []any) error {
	for _, key := range closeKeys {
		if err := a.g.SetKeybinding(viewName, key, gocui.ModNone, closeHandler); err != nil {
			return err
		}
	}
	if err := a.g.SetKeybinding(viewName, 'j', gocui.ModNone, a.scrollModalDown); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(viewName, gocui.KeyArrowDown, gocui.ModNone, a.scrollModalDown); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(viewName, 'k', gocui.ModNone, a.scrollModalUp); err != nil {
		return err
	}
	if err := a.g.SetKeybinding(viewName, gocui.KeyArrowUp, gocui.ModNone, a.scrollModalUp); err != nil {
		return err
	}
	return nil
}

// focusView switches focus to the panel at the given index in viewOrder.
// Refreshes the footer since its hints are context-sensitive to focus.
func (a *App) focusView(g *gocui.Gui, index int) error {
	// Tab/1-4 are global keybindings, so without this guard they'd still
	// fire while a modal or the filter input is focused and drawn on top —
	// silently switching panels underneath while the overlay stays stuck
	// on screen.
	if a.activeModal != "" || a.filterOpen {
		return nil
	}

	a.focused = index
	if _, err := g.SetCurrentView(viewOrder[index]); err != nil {
		return err
	}
	return a.refreshStatus(g)
}

// focusViewHandler returns a keybinding handler that jumps straight to the
// panel at the given index — used for the 1-4 shortcuts.
func (a *App) focusViewHandler(index int) func(g *gocui.Gui, v *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		return a.focusView(g, index)
	}
}

func (a *App) nextView(g *gocui.Gui, v *gocui.View) error {
	return a.focusView(g, (a.focused+1)%len(viewOrder))
}

func (a *App) syncKeybinding(g *gocui.Gui, v *gocui.View) error {
	return a.sync(g)
}

// itemCount returns how many real data rows the given view currently holds,
// used to clamp cursor movement to actual content rather than blank lines.
func (a *App) itemCount(viewName string) int {
	switch viewName {
	case "courses":
		return len(a.visibleCourses)
	case "assignments":
		return len(a.visibleAssignments)
	case "dashboard":
		return len(a.visibleTodo)
	case filesModalName:
		return len(a.files)
	default:
		return 0
	}
}

// cursorDown/cursorUp move the selection and, for assignments/dashboard,
// live-update the Detail panel to match — the same way lazygit's file list
// updates its diff pane on every selection change, without needing Enter.
func (a *App) cursorDown(g *gocui.Gui, v *gocui.View) error {
	if err := a.moveCursor(v, 1); err != nil {
		return err
	}
	if err := a.markInteracted(g); err != nil {
		return err
	}
	return a.syncDetail(g, v.Name())
}

func (a *App) cursorUp(g *gocui.Gui, v *gocui.View) error {
	if err := a.moveCursor(v, -1); err != nil {
		return err
	}
	if err := a.markInteracted(g); err != nil {
		return err
	}
	return a.syncDetail(g, v.Name())
}

// markInteracted flips hasInteracted on (a no-op past the first call) and
// turns on row highlighting immediately, rather than waiting for the next
// unrelated layout pass.
func (a *App) markInteracted(g *gocui.Gui) error {
	if a.hasInteracted {
		return nil
	}
	a.hasInteracted = true
	return a.refreshHighlight(g)
}

// moveCursor moves the selection by dy lines, scrolling the view's origin as
// needed, and clamps to [0, itemCount-1] so selection never lands past the
// last real row.
func (a *App) moveCursor(v *gocui.View, dy int) error {
	max := a.itemCount(v.Name())
	if max == 0 {
		return nil
	}

	_, cy := v.Cursor()
	_, oy := v.Origin()
	// InnerHeight, not Size — in this gocui version Size() includes the
	// border rows, so using it here overshoots the real visible row count
	// and breaks scroll-to-follow on short panels (e.g. Courses).
	_, height := v.InnerSize()

	target := oy + cy + dy
	if target < 0 {
		target = 0
	}
	if target > max-1 {
		target = max - 1
	}

	newOy := oy
	newCy := target - oy
	if newCy < 0 {
		newOy = target
		newCy = 0
	} else if newCy >= height {
		newOy = target - height + 1
		newCy = height - 1
	}

	if newOy != oy {
		v.SetOrigin(0, newOy)
	}
	v.SetCursor(0, newCy)
	return nil
}

// selectCourse loads assignments for whichever course line is currently
// selected in the "courses" view.
func (a *App) selectCourse(g *gocui.Gui, v *gocui.View) error {
	idx := selectedIndex(v)
	if idx < 0 || idx >= len(a.visibleCourses) {
		return nil
	}

	course := a.visibleCourses[idx]
	a.selectedCourseID = course.ID

	if err := a.markInteracted(g); err != nil {
		return err
	}

	// Re-render immediately so the active-course highlight in Courses
	// itself updates right away, not just on the next sync/filter change.
	if err := a.renderCourses(g, a.courses); err != nil {
		return err
	}

	if cached, ok := a.cache.Assignments[course.ID]; ok {
		if err := a.renderAssignments(g, cached); err != nil {
			return err
		}
	}

	a.loadAssignments(course.ID)

	return nil
}

// openInBrowser opens the selected assignment's (or to-do item's) Canvas
// page in the user's default browser.
func (a *App) openInBrowser(g *gocui.Gui, v *gocui.View) error {
	idx := selectedIndex(v)

	var url string
	switch v.Name() {
	case "assignments":
		if idx < 0 || idx >= len(a.visibleAssignments) {
			return nil
		}
		url = a.visibleAssignments[idx].HTMLURL
	case "dashboard":
		if idx < 0 || idx >= len(a.visibleTodo) {
			return nil
		}
		url = a.visibleTodo[idx].HTMLURL
	default:
		return nil
	}

	if url == "" {
		a.message = colorize(ansiDim, "no URL for this item")
		return a.refreshStatus(g)
	}

	if err := openBrowser(url); err != nil {
		a.message = colorize(ansiRed, fmt.Sprintf("failed to open browser: %v", err))
	} else {
		a.message = colorize(ansiGreen, "opened in browser")
	}

	return a.refreshStatus(g)
}
