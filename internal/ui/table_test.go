package ui

import (
	"strings"
	"testing"
)

func TestAlignRows(t *testing.T) {
	rows := [][]string{
		{"OVERDUE", "3d ago", "LISTA I - EXERCÍCIOS"},
		{"", "in 5d", "PROVA I"},
		{"DONE", "in 12d", "Primeiro Desafio de Modelagem Arquitetural"},
	}

	lines := alignRows(rows)
	if len(lines) != len(rows) {
		t.Fatalf("got %d lines, want %d", len(lines), len(rows))
	}

	for i, line := range lines {
		t.Logf("%q", line)
		if !strings.HasSuffix(line, rows[i][2]) {
			t.Errorf("line %d = %q, want suffix %q (last column must stay ragged/unpadded)", i, line, rows[i][2])
		}
	}

	// Every row's second column should start at the same offset, since the
	// first column ("OVERDUE" is the widest cell) must be padded uniformly.
	firstColWidth := len([]rune("OVERDUE")) + 2
	for i, line := range lines {
		if len([]rune(line)) < firstColWidth {
			t.Fatalf("line %d too short: %q", i, line)
		}
		gotOffset := strings.Index(line, rows[i][1])
		if gotOffset != firstColWidth {
			t.Errorf("line %d: second column starts at %d, want %d (%q)", i, gotOffset, firstColWidth, line)
		}
	}
}

func TestAlignRowsEmpty(t *testing.T) {
	if got := alignRows(nil); got != nil {
		t.Errorf("alignRows(nil) = %#v, want nil", got)
	}
}
