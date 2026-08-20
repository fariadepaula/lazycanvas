package canvas

import "fmt"

type Assignment struct {
	ID             int         `json:"id"`
	Name           string      `json:"name"`
	Description    string      `json:"description"`
	DueAt          *string     `json:"due_at"`
	PointsPossible float64     `json:"points_possible"`
	HTMLURL        string      `json:"html_url"`
	Submission     *Submission `json:"submission"`
}

type Submission struct {
	SubmittedAt   *string  `json:"submitted_at"`
	WorkflowState string   `json:"workflow_state"`
	Score         *float64 `json:"score"`
	Missing       bool     `json:"missing"`
	Late          bool     `json:"late"`
}

func (c *Client) ListAssignments(courseID int) ([]Assignment, error) {
	path := fmt.Sprintf("/v1/courses/%d/assignments?include[]=submission&per_page=100", courseID)
	return FetchAllPages[Assignment](c, path)
}
