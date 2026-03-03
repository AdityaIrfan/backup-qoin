package models

// LoginResponse represents the successful login response
type LoginResponse struct {
	Token string `json:"token"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string                 `json:"error"`
	Details []ValidationErrorField `json:"details,omitempty"`
}

// ValidationErrorField represents a validation error for a specific field
type ValidationErrorField struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
