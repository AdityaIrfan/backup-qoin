package contracts

import (
	"backend/models"

	"github.com/google/uuid"
)

// UserRepository defines the interface for user database operations
type UserRepository interface {
	FindByUsername(username string) (*models.User, error)
	Create(user *models.User) error
	FindByID(id uuid.UUID) (*models.User, error)
}
