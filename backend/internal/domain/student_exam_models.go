package domain

import (
	"encoding/json"
	"time"
)

type Answer struct {
	ID            int64      `json:"id"`
	ExamID        int64      `json:"exam_id"`
	ExamSessionID int64      `json:"exam_session_id"`
	QuestionID    int64      `json:"question_id"`
	StudentID     int64      `json:"student_id"`
	QuestionOrder int        `json:"question_order"`
	AnswerOrder   string     `json:"answer_order"`
	Answer        string     `json:"answer"`
	IsCorrect     string     `json:"is_correct"` // Y | N
	ManualScore   *float64   `json:"manual_score"`
	IsGraded      string     `json:"is_graded"` // Y | N
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Question      *Question  `json:"question,omitempty"`
}

type Grade struct {
	ID            int64      `json:"id"`
	ExamID        int64      `json:"exam_id"`
	ExamSessionID int64      `json:"exam_session_id"`
	StudentID     int64      `json:"student_id"`
	Duration      int64      `json:"duration"` // milliseconds
	StartTime     *time.Time `json:"start_time"`
	EndTime       *time.Time `json:"end_time"`
	TotalCorrect  *int       `json:"total_correct"`
	Grade         *float64   `json:"grade"`
	LeaveCount    int        `json:"leave_count"`
	IsBlocked     bool       `json:"is_blocked"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type TypeBreakdownItem struct {
	Type           string  `json:"type"`
	Label          string  `json:"label"`
	TotalQuestions int     `json:"total_questions"`
	CorrectCount   int     `json:"correct_count"`
	GradedCount    int     `json:"graded_count"`
	PendingCount   int     `json:"pending_count"`
	IsManual       bool    `json:"is_manual"`
	Weight         float64 `json:"weight"`
	AvgScore       float64 `json:"avg_score"`
	WeightedScore  float64 `json:"weighted_score"`
}

type GradeSummary struct {
	TotalCorrect int                 `json:"total_correct"`
	Grade        float64             `json:"grade"`
	Breakdown    []TypeBreakdownItem `json:"breakdown"`
}

type StudentDashboardItem struct {
	ExamGroup          ExamGroup   `json:"exam_group"`
	Exam               Exam        `json:"exam"`
	ExamSession        ExamSession `json:"exam_session"`
	Grade              Grade       `json:"grade"`
	ManualTotalCount   int         `json:"manual_total_count"`
	ManualPendingCount int         `json:"manual_pending_count"`
}

// WorkspaceOption represents a sanitized option sent to the student workspace (no answer keys).
type WorkspaceOption struct {
	Index int     `json:"index"`
	Text  *string `json:"text"`
	Image *string `json:"image"`
}

type WorkspaceQuestion struct {
	AnswerID      int64             `json:"answer_id"`
	QuestionID    int64             `json:"question_id"`
	QuestionOrder int               `json:"question_order"`
	Type          string            `json:"type"`
	Question      string            `json:"question"`
	Image         *string           `json:"image"`
	Options       []WorkspaceOption `json:"options"`
	Premises      []string          `json:"premises,omitempty"`
	Responses     []string          `json:"responses,omitempty"`
	AnswerOrder   []int             `json:"answer_order"`
	StudentAnswer json.RawMessage   `json:"student_answer"`
}
