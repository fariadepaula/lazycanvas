package canvas

import (
	"fmt"
	"io"
)

type File struct {
	ID          int    `json:"id"`
	Filename    string `json:"filename"`
	DisplayName string `json:"display_name"`
	URL         string `json:"url"`
	Size        int    `json:"size"`
	ContentType string `json:"content-type"`
}

func (c *Client) ListFiles(courseID int) ([]File, error) {
	path := fmt.Sprintf("/v1/courses/%d/files?per_page=100", courseID)
	return FetchAllPages[File](c, path)
}

// DownloadFile streams a file's content from its (already authenticated,
// absolute) download URL. Caller must close the returned reader.
func (c *Client) DownloadFile(url string) (io.ReadCloser, error) {
	resp, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, &StatusError{Code: resp.StatusCode, Status: resp.Status}
	}
	return resp.Body, nil
}
