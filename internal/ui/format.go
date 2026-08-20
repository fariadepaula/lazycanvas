package ui

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"
)

// formatDue renders a Canvas RFC3339 due_at timestamp in the local timezone.
// Falls back to the raw string if it doesn't parse. Used in Detail, where
// precision matters more than scannability.
func formatDue(raw string) string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return raw
	}
	return t.Local().Format("2006-01-02 15:04")
}

// formatDueRelative renders a due date the way a list row wants it: compact
// and scannable rather than precise. Detail shows the exact timestamp
// (formatDue); list rows show this instead.
func formatDueRelative(raw string) string {
	due, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return raw
	}

	d := time.Until(due)
	switch {
	case d < 0:
		return humanizeDuration(-d) + " ago"
	case d < 7*24*time.Hour:
		return "in " + humanizeDuration(d)
	default:
		return due.Local().Format("Jan 2")
	}
}

func humanizeDuration(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "<1m"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

var (
	htmlBreakTags = regexp.MustCompile(`(?i)<\s*(br|/p|/div|/li|/tr)\s*/?\s*>`)
	htmlTags      = regexp.MustCompile(`<[^>]*>`)
	blankLines    = regexp.MustCompile(`\n{3,}`)
)

// stripHTML turns a Canvas assignment description (raw HTML) into readable
// plain text for a terminal: break/paragraph tags become newlines, every
// other tag is dropped, and HTML entities are unescaped.
func stripHTML(s string) string {
	if s == "" {
		return ""
	}
	s = htmlBreakTags.ReplaceAllString(s, "\n")
	s = htmlTags.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = blankLines.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}
