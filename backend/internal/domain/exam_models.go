package domain

import (
	"encoding/json"
	"time"
)

type MatchingPair struct {
	Premis string `json:"premis"`
	Respon string `json:"respon"`
}

type Question struct {
	ID           int64           `json:"id"`
	SchoolID     int64           `json:"school_id"`
	LessonID     *int64          `json:"lesson_id"`
	ClassroomID  *int64          `json:"classroom_id"`
	Type         string          `json:"type"`       // pg | pg_kompleks | benar_salah | menjodohkan | isian | uraian
	Difficulty   *string         `json:"difficulty"` // mudah | sedang | sulit
	Kompetensi   *string         `json:"kompetensi"`
	Question     string          `json:"question"`
	Image        *string         `json:"image"`
	Option1      *string         `json:"option_1"`
	Option1Image *string         `json:"option_1_image"`
	Option2      *string         `json:"option_2"`
	Option2Image *string         `json:"option_2_image"`
	Option3      *string         `json:"option_3"`
	Option3Image *string         `json:"option_3_image"`
	Option4      *string         `json:"option_4"`
	Option4Image *string         `json:"option_4_image"`
	Option5      *string         `json:"option_5"`
	Option5Image *string         `json:"option_5_image"`
	Answer       json.RawMessage `json:"answer"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	Lesson       *Lesson         `json:"lesson,omitempty"`
	Classroom    *Classroom      `json:"classroom,omitempty"`
}

type QuestionWeights map[string]float64

type Exam struct {
	ID              int64           `json:"id"`
	SchoolID        int64           `json:"school_id"`
	Title           string          `json:"title"`
	LessonID        int64           `json:"lesson_id"`
	Duration        int             `json:"duration"`
	Description     string          `json:"description"`
	RandomQuestion  string          `json:"random_question"` // Y | N
	RandomAnswer    string          `json:"random_answer"`   // Y | N
	ShowAnswer      string          `json:"show_answer"`     // Y | N
	QuestionWeights QuestionWeights `json:"question_weights"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	Lesson          *Lesson         `json:"lesson,omitempty"`
	Classrooms      []Classroom     `json:"classrooms,omitempty"`
	QuestionsCount  int64           `json:"questions_count"`
}

type ExamSession struct {
	ID                   int64       `json:"id"`
	SchoolID             int64       `json:"school_id"`
	ExamID               int64       `json:"exam_id"`
	Title                string      `json:"title"`
	Token                string      `json:"token"`
	TokenLastRefreshedAt *time.Time  `json:"token_last_refreshed_at"`
	StartTime            time.Time   `json:"start_time"`
	EndTime              time.Time   `json:"end_time"`
	CreatedAt            time.Time   `json:"created_at"`
	UpdatedAt            time.Time   `json:"updated_at"`
	Exam                 *Exam       `json:"exam,omitempty"`
	ExamGroupsCount      int64       `json:"exam_groups_count"`
}

type ExamGroup struct {
	ID            int64     `json:"id"`
	ExamID        int64     `json:"exam_id"`
	ExamSessionID int64     `json:"exam_session_id"`
	StudentID     int64     `json:"student_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Student       *Student  `json:"student,omitempty"`
}
