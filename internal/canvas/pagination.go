package canvas

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// FetchAllPages performs a GET against path and follows Canvas's Link-header
// pagination (rel="next") until exhausted, decoding every page's JSON array
// into a single slice.
func FetchAllPages[T any](c *Client, path string) ([]T, error) {
	var all []T
	next := path

	for next != "" {
		resp, err := c.Get(next)
		if err != nil {
			return nil, err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading response: %w", err)
		}

		if resp.StatusCode != 200 {
			return nil, &StatusError{Code: resp.StatusCode, Status: resp.Status, Body: string(body)}
		}

		var page []T
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, fmt.Errorf("decoding page: %w", err)
		}
		all = append(all, page...)

		next = nextLink(resp.Header.Get("Link"))
	}

	return all, nil
}

// nextLink extracts the rel="next" URL from an RFC 5988 Link header, e.g.:
// `<https://host/api/v1/courses?page=2>; rel="next", <...>; rel="last"`
func nextLink(header string) string {
	if header == "" {
		return ""
	}

	for part := range strings.SplitSeq(header, ",") {
		segments := strings.Split(strings.TrimSpace(part), ";")
		if len(segments) < 2 {
			continue
		}

		url := strings.Trim(strings.TrimSpace(segments[0]), "<>")
		for _, seg := range segments[1:] {
			if strings.TrimSpace(seg) == `rel="next"` {
				return url
			}
		}
	}

	return ""
}
