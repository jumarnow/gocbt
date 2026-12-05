package domain

import (
	"encoding/json"
	"time"
)

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"` // "admin" | "guru"
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Lessons   []Lesson  `json:"lessons,omitempty"`
}

type Lesson struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Classroom struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Student struct {
	ID          int64      `json:"id"`
	ClassroomID int64      `json:"classroom_id"`
	NISN        string     `json:"nisn"`
	Name        string     `json:"name"`
	Password    string     `json:"-"`
	Gender      string     `json:"gender"` // "L" | "P"
	SessionID   *string    `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Classroom   *Classroom `json:"classroom,omitempty"`
}

type Setting struct {
	ID                     int64           `json:"id"`
	AppName                string          `json:"app_name"`
	AppLogo                *string         `json:"app_logo"`
	EnableMinTimeSubmit    bool            `json:"enable_min_time_submit"`
	MinTimeSubmit          int             `json:"min_time_submit"`
	EnableAutoBlock        bool            `json:"enable_auto_block"`
	EnableAutoRefreshToken bool            `json:"enable_auto_refresh_token"`
	AutoRefreshTokenTime   int             `json:"auto_refresh_token_time"`
	ExamCardSettings       json.RawMessage `json:"exam_card_settings,omitempty"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

type PublicSetting struct {
	AppName string  `json:"app_name"`
	AppLogo *string `json:"app_logo"`
}

type LicenseInfo struct {
	ExpiredAt            *string `json:"expired_at"`
	ExpiredAtFormatted   *string `json:"expired_at_formatted"`
	IsExpired            bool    `json:"is_expired"`
	DaysRemaining        *int    `json:"days_remaining"`
	MaxStudents          *int    `json:"max_students"`
	CurrentStudents      int64   `json:"current_students"`
	RemainingStudentQuota *int64 `json:"remaining_student_quota"`
	IsStudentLimitReached bool   `json:"is_student_limit_reached"`
}

type AuthSubject struct {
	Type      string `json:"type"` // "user" | "student"
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role"` // "admin" | "guru" | "student"
	Email     string `json:"email,omitempty"`
	NISN      string `json:"nisn,omitempty"`
	SessionID string `json:"-"`
	LessonIDs []int64 `json:"lesson_ids,omitempty"`
}
