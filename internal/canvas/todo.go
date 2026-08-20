package canvas

// TodoItem represents an entry from /users/self/todo — an assignment the
// student still needs to submit or (for teachers) grade. We only care about
// the student side for now.
type TodoItem struct {
	Type       string      `json:"type"`
	Assignment *Assignment `json:"assignment"`
	CourseID   int         `json:"course_id"`
	HTMLURL    string      `json:"html_url"`
}

func (c *Client) ListTodo() ([]TodoItem, error) {
	return FetchAllPages[TodoItem](c, "/v1/users/self/todo?per_page=100")
}
