package canvas

import "testing"

func TestNormalizeBaseURL(t *testing.T) {
	cases := map[string]string{
		"https://yourschool.instructure.com":      "https://yourschool.instructure.com/api",
		"https://yourschool.instructure.com/":     "https://yourschool.instructure.com/api",
		"https://yourschool.instructure.com/api":  "https://yourschool.instructure.com/api",
		"https://yourschool.instructure.com/api/": "https://yourschool.instructure.com/api",
	}

	for input, want := range cases {
		if got := normalizeBaseURL(input); got != want {
			t.Errorf("normalizeBaseURL(%q) = %q, want %q", input, got, want)
		}
	}
}
