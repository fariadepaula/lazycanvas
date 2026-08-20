package canvas

type Course struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	CourseCode string `json:"course_code"`
	CreatedAt  string `json:"created_at"`
}

func (c *Client) ListCourses() ([]Course, error) {
	return FetchAllPages[Course](c, "/v1/courses?enrollment_state=active&per_page=100")
}
