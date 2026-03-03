package contracts

import (
	"backend/models"

	"github.com/google/uuid"
)

// UserService defines the interface for user business logic
type UserService interface {
	Login(username, password string) (string, error)
	Register(username, password string) error
	GetUserByID(id uuid.UUID) (*models.User, error)
}
