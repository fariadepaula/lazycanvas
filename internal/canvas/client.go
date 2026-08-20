package canvas

import (
	"fmt"
	"net/http"
	"strings"
)

// StatusError is returned when Canvas responds with a non-200 status. Code
// lets callers branch on specific cases (e.g. 403 meaning "you don't have
// access to this") without parsing the error string; Body carries the raw
// response for anyone who wants more detail than the short Error() message.
type StatusError struct {
	Code   int
	Status string
	Body   string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("canvas returned %s", e.Status)
}

type AuthTransport struct {
	Token string
	Base  http.RoundTripper
}

func (t *AuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.Token)
	req.Header.Set("Accept", "application/json")

	return t.Base.RoundTrip(req)
}

type Client struct {
	httpClient *http.Client
	baseURL    string
}

// NewClient builds a client from a plain institution URL, e.g.
// "https://yourschool.instructure.com" — the same thing you'd see in a
// browser. The "/api" path prefix Canvas's REST API actually lives under is
// an implementation detail this package owns, not something users should
// have to know to type; normalizeBaseURL adds it. A URL that already has a
// trailing "/api" (or a trailing slash, or both) is also accepted, so
// existing config files written before this normalization still work.
func NewClient(baseURL, token string) *Client {
	transport := &AuthTransport{
		Token: token,
		Base:  http.DefaultTransport,
	}

	return &Client{
		baseURL: normalizeBaseURL(baseURL),
		httpClient: &http.Client{
			Transport: transport,
		},
	}
}

func normalizeBaseURL(baseURL string) string {
	baseURL = strings.TrimRight(baseURL, "/")
	baseURL = strings.TrimSuffix(baseURL, "/api")
	return baseURL + "/api"
}

// Get issues a GET request. path may be a base-relative path (e.g. "/v1/courses")
// or an absolute URL (as returned in pagination Link headers).
func (c *Client) Get(path string) (*http.Response, error) {
	url := path
	if !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		url = c.baseURL + path
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	return c.httpClient.Do(req)
}
