package ui

import (
	"fmt"

	"github.com/jesseduffield/gocui"
)

const downloadResultModalName = "download-result-modal"

// showDownloadResult announces a finished download the moment it's actually
// done, regardless of what's on screen at that point — this is what
// replaced watching a modal stay open during the download itself.
//
// If something else already owns the screen (another modal, or the filter
// input), this deliberately doesn't interrupt it — popping up over
// whatever the user is doing right now would be worse than the problem
// it's solving. It falls back to the footer message in that case, same as
// before this existed.
func (a *App) showDownloadResult(g *gocui.Gui, dir string, downloaded, skipped int, items []downloadItem, failures []string) error {
	if a.activeModal != "" || a.filterOpen {
		a.message = downloadSummary(dir, downloaded, skipped, failures)
		return a.refreshStatus(g)
	}

	x0, y0, x1, y1 := centeredModalRect(g, 6, 2)
	if x1 <= x0 || y1 <= y0 {
		a.message = downloadSummary(dir, downloaded, skipped, failures)
		return a.refreshStatus(g)
	}

	mv, err := g.SetView(downloadResultModalName, x0, y0, x1, y1, 0)
	if err != nil {
		if !isUnknownView(err) {
			return err
		}
		mv.Wrap = true
		mv.FrameColor = activeBorderColor
		mv.TitleColor = activeBorderColor
	}

	mv.Title = "Download complete"
	if len(failures) > 0 {
		mv.Title = "Download finished with errors"
	}

	mv.Clear()
	mv.SetOrigin(0, 0)
	mv.SetCursor(0, 0)
	fmt.Fprintf(mv, "Saved to %s\n\n", dir)

	rows := make([][]string, len(items))
	for i, item := range items {
		rows[i] = []string{downloadIcon(item.state), fileDisplayName(item.file)}
	}
	lines := alignRows(rows)
	for i, line := range lines {
		item := items[i]
		fmt.Fprintln(mv, colorize(downloadRowColor(item.state), line))
		if item.state == downloadFailed && item.errMsg != "" {
			fmt.Fprintf(mv, "    %s\n", colorize(ansiDim, item.errMsg))
		}
	}

	a.activeModal = "download-result"

	if _, err := g.SetViewOnTop(downloadResultModalName); err != nil {
		return err
	}
	if _, err := g.SetCurrentView(downloadResultModalName); err != nil {
		return err
	}

	return a.refreshStatus(g)
}

func (a *App) closeDownloadResultModal(g *gocui.Gui, v *gocui.View) error {
	if err := g.DeleteView(downloadResultModalName); err != nil && !isUnknownView(err) {
		return err
	}
	a.activeModal = ""
	if _, err := g.SetCurrentView(viewOrder[a.focused]); err != nil && !isUnknownView(err) {
		return err
	}
	return a.refreshStatus(g)
}
