package ui

import "github.com/jesseduffield/gocui"

const detailModalName = "detail-modal"

// openDetailModal expands the Detail panel into a larger, centered overlay
// — for reading a full assignment description comfortably rather than
// squinting at whatever sliver of screen the panel normally gets.
func (a *App) openDetailModal(g *gocui.Gui, v *gocui.View) error {
	x0, y0, x1, y1 := centeredModalRect(g, 4, 2)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}

	mv, err := g.SetView(detailModalName, x0, y0, x1, y1, 0)
	if err != nil {
		if !isUnknownView(err) {
			return err
		}
		mv.Title = "Detail"
		mv.Wrap = true
		mv.FrameColor = activeBorderColor
		mv.TitleColor = activeBorderColor
	}

	g.CopyContent(v, mv)
	mv.SetOrigin(0, 0)

	if _, err := g.SetViewOnTop(detailModalName); err != nil {
		return err
	}
	if _, err := g.SetCurrentView(detailModalName); err != nil {
		return err
	}

	a.activeModal = "detail"
	return a.refreshStatus(g)
}

func (a *App) closeDetailModal(g *gocui.Gui, v *gocui.View) error {
	if err := g.DeleteView(detailModalName); err != nil && !isUnknownView(err) {
		return err
	}

	a.activeModal = ""
	if _, err := g.SetCurrentView("detail"); err != nil {
		return err
	}
	return a.refreshStatus(g)
}

// centeredModalRect computes a screen-centered overlay rect with the given
// margins, always leaving the footer visible below it.
func centeredModalRect(g *gocui.Gui, sideMargin, topMargin int) (x0, y0, x1, y1 int) {
	maxX, maxY := g.Size()
	return sideMargin, topMargin, maxX - sideMargin - 1, maxY - statusHeight - topMargin - 1
}

// scrollModalDown/scrollModalUp scroll whatever view triggered them — reused
// across every text-scroll overlay (Detail, Help, Grades) since they operate
// generically on the view they're bound to.
func (a *App) scrollModalDown(g *gocui.Gui, v *gocui.View) error {
	ox, oy := v.Origin()
	v.SetOrigin(ox, oy+1)
	return nil
}

func (a *App) scrollModalUp(g *gocui.Gui, v *gocui.View) error {
	ox, oy := v.Origin()
	if oy == 0 {
		return nil
	}
	v.SetOrigin(ox, oy-1)
	return nil
}
