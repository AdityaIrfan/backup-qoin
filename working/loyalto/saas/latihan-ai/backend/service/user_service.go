package service

import (
	"backend/contracts"
	"backend/helpers"
	"backend/models"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// UserService implements contracts.UserService
type UserService struct {
	userRepo contracts.UserRepository
}

// NewUserService creates a new user service instance
func NewUserService(userRepo contracts.UserRepository) contracts.UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// Login handles user login
func (s *UserService) Login(username, password string) (string, error) {
	// Validate username
	usernameErrors := helpers.ValidateUsernameRequirements(username)
	if len(usernameErrors) > 0 {
		return "", fmt.Errorf("username validation failed: %v", usernameErrors)
	}

	// Validate password
	passwordErrors := helpers.ValidatePasswordRequirements(password)
	if len(passwordErrors) > 0 {
		return "", fmt.Errorf("password validation failed: %v", passwordErrors)
	}

	// Check if user exists
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, errors.New("record not found")) {
			return "", errors.New("username not found, please register first")
		}
		return "", fmt.Errorf("database error: %w", err)
	}

	// Validate password
	if !helpers.ValidatePassword(password, user.PasswordSalt, user.PasswordHash) {
		return "", errors.New("invalid password")
	}

	// Generate JWT token
	token, err := helpers.GenerateToken(user)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}

// Register handles user registration
func (s *UserService) Register(username, password string) error {
	// Validate username
	usernameErrors := helpers.ValidateUsernameRequirements(username)
	if len(usernameErrors) > 0 {
		return fmt.Errorf("username validation failed: %v", usernameErrors)
	}

	// Validate password
	passwordErrors := helpers.ValidatePasswordRequirements(password)
	if len(passwordErrors) > 0 {
		return fmt.Errorf("password validation failed: %v", passwordErrors)
	}

	// Check if username already exists
	existingUser, err := s.userRepo.FindByUsername(username)
	if err == nil && existingUser != nil {
		return errors.New("username already exists")
	}

	// Generate salt and hash password
	salt, err := helpers.GenerateSalt()
	if err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	passwordHash := helpers.HashPassword(password, salt)

	// Create new user
	newUser := &models.User{
		ID:           uuid.New(),
		Username:     username,
		PasswordHash: passwordHash,
		PasswordSalt: salt,
	}

	// Save user to database
	err = s.userRepo.Create(newUser)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(id uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	return user, nil
}
