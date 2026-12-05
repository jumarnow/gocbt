package response

import (
	"encoding/json"
	"net/http"
)

// Envelope is the standard JSON response structure across all API endpoints.
type Envelope struct {
	Success bool              `json:"success"`
	Message string            `json:"message,omitempty"`
	Data    any               `json:"data,omitempty"`
	Meta    *PaginationMeta   `json:"meta,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
	Code    string            `json:"code,omitempty"`
}

// PaginationMeta provides standard pagination metadata.
type PaginationMeta struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	LastPage    int   `json:"last_page"`
}

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func OK(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Created(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusCreated, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Paginated(w http.ResponseWriter, data any, page, perPage int, total int64) {
	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	if lastPage < 1 {
		lastPage = 1
	}
	JSON(w, http.StatusOK, Envelope{
		Success: true,
		Data:    data,
		Meta: &PaginationMeta{
			CurrentPage: page,
			PerPage:     perPage,
			Total:       total,
			LastPage:    lastPage,
		},
	})
}

func Error(w http.ResponseWriter, status int, message string, code ...string) {
	env := Envelope{
		Success: false,
		Message: message,
	}
	if len(code) > 0 && code[0] != "" {
		env.Code = code[0]
	}
	JSON(w, status, env)
}

func ValidationError(w http.ResponseWriter, message string, fieldErrors map[string]string) {
	JSON(w, http.StatusUnprocessableEntity, Envelope{
		Success: false,
		Message: message,
		Errors:  fieldErrors,
	})
}
