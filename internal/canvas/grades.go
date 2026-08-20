package canvas

// Enrollment carries the grade fields Canvas adds to a course's enrollments
// when the request includes total_scores. Only the fields we use are
// modeled — the real response has more.
type Enrollment struct {
	Type                       string   `json:"type"`
	ComputedCurrentScore       *float64 `json:"computed_current_score"`
	ComputedCurrentGrade       *string  `json:"computed_current_grade"`
	ComputedCurrentLetterGrade *string  `json:"computed_current_letter_grade"`
}

// CourseGrade is a course as returned with include[]=total_scores — a
// separate, narrower type from Course since this is a distinct on-demand
// fetch (see ListCoursesWithGrades), not part of the regular courses sync.
type CourseGrade struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	Enrollments []Enrollment `json:"enrollments"`
}

// StudentEnrollment returns this course's student enrollment record, if
// present — the one carrying the grade fields we care about.
func (c CourseGrade) StudentEnrollment() (Enrollment, bool) {
	for _, e := range c.Enrollments {
		if e.Type == "student" {
			return e, true
		}
	}
	if len(c.Enrollments) > 0 {
		return c.Enrollments[0], true
	}
	return Enrollment{}, false
}

// ListCoursesWithGrades fetches active courses with their current grade
// included — a separate on-demand call (not folded into ListCourses) so
// the regular sync path doesn't pay for grade data most views don't need.
func (c *Client) ListCoursesWithGrades() ([]CourseGrade, error) {
	return FetchAllPages[CourseGrade](c, "/v1/courses?enrollment_state=active&include[]=total_scores&per_page=100")
}
