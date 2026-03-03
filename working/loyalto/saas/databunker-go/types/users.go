package types

import "time"

// User represents a user record in databunker
type User struct {
	Token     string                 `json:"token,omitempty"`
	Email     string                 `json:"email,omitempty"`
	Phone     string                 `json:"phone,omitempty"`
	Login     string                 `json:"login,omitempty"`
	Firstname string                 `json:"fname,omitempty"`
	Lastname  string                 `json:"lname,omitempty"`
	Country   string                 `json:"country,omitempty"`
	Custom    map[string]interface{} `json:"custom,omitempty"`
	CreatedAt time.Time              `json:"created_at,omitempty"`
	UpdatedAt time.Time              `json:"updated_at,omitempty"`
}

// CreateUserRequest represents a request to create a user
type CreateUserRequest struct {
	Email     string                 `json:"email,omitempty"`
	Phone     string                 `json:"phone,omitempty"`
	Login     string                 `json:"login,omitempty"`
	Firstname string                 `json:"fname,omitempty"`
	Lastname  string                 `json:"lname,omitempty"`
	Country   string                 `json:"country,omitempty"`
	Custom    map[string]interface{} `json:"custom,omitempty"`
	CreatedAt time.Time              `json:"created_at,omitempty"`
}

// UpdateUserRequest represents a request to update a user
type UpdateUserRequest struct {
	Email     *string                `json:"email,omitempty"`
	Phone     *string                `json:"phone,omitempty"`
	Login     *string                `json:"login,omitempty"`
	Firstname *string                `json:"fname,omitempty"`
	Lastname  *string                `json:"lname,omitempty"`
	Country   *string                `json:"country,omitempty"`
	Custom    map[string]interface{} `json:"custom,omitempty"`
	UpdatedAt time.Time              `json:"updated_at,omitempty"`
}

// UserResponse represents the response when creating/updating a user
type UserResponse struct {
	Status string `json:"status"`
	Token  string `json:"token,omitempty"`
	User   *User  `json:"data,omitempty"`
}
