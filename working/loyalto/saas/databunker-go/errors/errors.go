package errors

import "fmt"

var (
	ErrInvalidBaseURL = fmt.Errorf("invalid base URL")
	ErrInvalidToken   = fmt.Errorf("invalid token")
)

type APIError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("API error (%d): %s - %s", e.StatusCode, e.Message, e.Details)
	}
	return fmt.Sprintf("API error (%d): %s", e.StatusCode, e.Message)
}

func NewAPIError(StatusCode int, message string) *APIError {
	return &APIError{
		StatusCode: StatusCode,
		Message:    message,
	}
}
