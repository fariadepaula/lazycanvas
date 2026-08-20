package ui

import "strings"

// alignRows column-aligns plain-text rows the way lazygit/lazynpm's list
// panels do (utils.RenderDisplayStrings there): every column but the last is
// padded to that column's widest cell, and the last column is left ragged
// since it's usually the variable-length one (here, the assignment name).
// Rows must be plain text — color is applied by the caller afterward, once
// per whole line, so padding math never has to account for escape codes.
func alignRows(rows [][]string) []string {
	if len(rows) == 0 {
		return nil
	}

	var widths []int
	for _, row := range rows {
		for i := 0; i < len(row)-1; i++ {
			for len(widths) <= i {
				widths = append(widths, 0)
			}
			if n := len([]rune(row[i])); n > widths[i] {
				widths[i] = n
			}
		}
	}

	lines := make([]string, len(rows))
	for r, row := range rows {
		var b strings.Builder
		for i, cell := range row {
			if i < len(row)-1 {
				b.WriteString(cell)
				b.WriteString(strings.Repeat(" ", widths[i]-len([]rune(cell))+2))
			} else {
				b.WriteString(cell)
			}
		}
		lines[r] = b.String()
	}
	return lines
}
