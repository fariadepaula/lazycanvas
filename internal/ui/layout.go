package ui

import (
	"fmt"

	goerrors "github.com/go-errors/errors"
	"github.com/jesseduffield/gocui"
)

// isUnknownView reports whether err is (or wraps) gocui.ErrUnknownView.
// gocui wraps its sentinel errors via go-errors/errors.Wrap, so a plain
// `err != gocui.ErrUnknownView` never matches — this is the check gocui
// itself uses internally for the same reason.
func isUnknownView(err error) bool {
	return goerrors.Is(err, gocui.ErrUnknownView)
}

// Layout proportions: left column (Courses/Assignments) vs. Detail's width;
// the top section (everything but To-do) vs. To-do's height; and how much
// of the left column Courses claims before Assignments takes the rest.
// Starting points, not gospel — tune freely once it's running.
const (
	leftWidthRatio     = 0.35
	topHeightRatio     = 0.70
	coursesHeightRatio = 0.25
)

// statusHeight is the screen rows reserved for the footer — also used by
// modal.go to keep it visible under an open overlay. This must be 2, not 1:
// gocui's View.InnerSize() always subtracts 2 rows for a border, even when
// Frame is false, so a 1-row-tall view has zero usable rows and silently
// draws nothing at all. 2 rows of allocation yields exactly 1 visible row.
const statusHeight = 2

func (a *App) layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	contentHeight := maxY - statusHeight
	leftWidth := int(float64(maxX) * leftWidthRatio)
	topHeight := int(float64(contentHeight) * topHeightRatio)
	coursesHeight := int(float64(topHeight) * coursesHeightRatio)

	rects := map[string][4]int{
		"courses":     {0, 0, leftWidth - 1, coursesHeight},
		"assignments": {0, coursesHeight + 1, leftWidth - 1, topHeight},
		"detail":      {leftWidth, 0, maxX - 1, topHeight},
		"dashboard":   {0, topHeight + 1, maxX - 1, contentHeight - 1},
		"status":      {0, contentHeight, maxX - 1, maxY},
	}

	// Pass 1: make sure every view exists before any of them populates
	// content — some content (e.g. the dashboard, which can trigger a
	// Detail refresh from cached data) reaches across into other views, so
	// none of that can safely happen until all views are already created.
	isNew := map[string]bool{}
	for _, name := range []string{"courses", "assignments", "dashboard", "detail", "status"} {
		r := rects[name]
		if _, err := g.SetView(name, r[0], r[1], r[2], r[3], 0); err != nil {
			if !isUnknownView(err) {
				return err
			}
			isNew[name] = true
		}
	}

	// Pass 2: populate first-creation content. Highlight isn't set here —
	// refreshHighlight below owns it.
	if isNew["courses"] {
		if err := a.renderCourses(g, a.courses); err != nil {
			return err
		}
	}

	if isNew["assignments"] {
		v, _ := g.View("assignments")
		fmt.Fprint(v, "select a course")
	}

	if isNew["detail"] {
		v, _ := g.View("detail")
		v.Wrap = true
		fmt.Fprint(v, detailSplash())
	}

	if isNew["dashboard"] {
		if err := a.renderTodo(g, a.todo); err != nil {
			return err
		}
	}

	if isNew["status"] {
		v, _ := g.View("status")
		v.Frame = false
		fmt.Fprint(v, a.statusLine())
	}

	if err := a.refreshTitles(g); err != nil {
		return err
	}
	if err := a.refreshBorders(g); err != nil {
		return err
	}
	if err := a.refreshHighlight(g); err != nil {
		return err
	}

	if g.CurrentView() == nil {
		if a.needsSetup {
			if err := a.openSetupModal(g, nil); err != nil {
				return err
			}
		} else if _, err := g.SetCurrentView(viewOrder[a.focused]); err != nil {
			return err
		}
	}

	return nil
}
