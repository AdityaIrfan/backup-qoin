package service

import (
	"backend/contracts"
	"backend/helpers"
	"backend/models"
	"backend/service"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// MockUserRepository is a mock implementation of UserRepository for testing
type MockUserRepository struct {
	users map[uuid.UUID]*models.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[uuid.UUID]*models.User),
	}
}

func (m *MockUserRepository) FindByUsername(username string) (*models.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, errors.New("record not found")
}

func (m *MockUserRepository) Create(user *models.User) error {
	// Check if username already exists
	for _, existingUser := range m.users {
		if existingUser.Username == user.Username {
			return errors.New("duplicate username")
		}
	}
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) FindByID(id uuid.UUID) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("record not found")
	}
	return user, nil
}

func setupTestService() (contracts.UserService, *MockUserRepository) {
	mockRepo := NewMockUserRepository()
	userService := service.NewUserService(mockRepo)
	return userService, mockRepo
}

func createTestUserInRepo(t *testing.T, repo *MockUserRepository, username, password string) *models.User {
	salt, err := helpers.GenerateSalt()
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	hash := helpers.HashPassword(password, salt)

	user := &models.User{
		ID:           uuid.New(),
		Username:     username,
		PasswordHash: hash,
		PasswordSalt: salt,
	}

	repo.users[user.ID] = user
	return user
}

// ============================================================================
// LOGIN TESTS
// ============================================================================

func TestUserService_Login_Success_ValidUser(t *testing.T) {
	// Arrange
	userService, mockRepo := setupTestService()
	createTestUserInRepo(t, mockRepo, "user01", "Test@12345")

	// Act
	token, err := userService.Login("user01", "Test@12345")

	// Assert
	if err != nil {
		t.Errorf("Expected successful login, got error: %v", err)
	}
	if token == "" {
		t.Error("Expected non-empty JWT token")
	}
}

func TestUserService_Login_UserNotFound_RegisterFirst(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	_, err := userService.Login("user01", "Test@12345")

	// Assert
	if err == nil {
		t.Error("Expected error when user not found")
	}
	if !strings.Contains(err.Error(), "register first") {
		t.Errorf("Expected 'register first' message, got: %v", err)
	}
}

func TestUserService_Login_InvalidPassword(t *testing.T) {
	// Arrange
	userService, mockRepo := setupTestService()
	createTestUserInRepo(t, mockRepo, "user01", "Test@12345")

	// Act
	_, err := userService.Login("user01", "Wrong@12345")

	// Assert
	if err == nil {
		t.Error("Expected error for invalid password")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "invalid") {
		t.Errorf("Expected 'invalid password' error, got: %v", err)
	}
}

// Username validation tests (5-10 characters)
func TestUserService_Login_UsernameTooShort(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	_, err := userService.Login("usr", "Test@12345")

	// Assert
	if err == nil {
		t.Error("Expected error for username too short (< 5 chars)")
	}
	if !strings.Contains(err.Error(), "username validation failed") {
		t.Errorf("Expected username validation error, got: %v", err)
	}
}

func TestUserService_Login_UsernameTooLong(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	_, err := userService.Login("verylonguser", "Test@12345")

	// Assert
	if err == nil {
		t.Error("Expected error for username too long (> 10 chars)")
	}
	if !strings.Contains(err.Error(), "username validation failed") {
		t.Errorf("Expected username validation error, got: %v", err)
	}
}

// Password validation tests (10-20 chars, 1 uppercase, 1 special, 1 number)
func TestUserService_Login_PasswordTooShort(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	_, err := userService.Login("user01", "Short1!")

	// Assert
	if err == nil {
		t.Error("Expected error for password too short (< 10 chars)")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

func TestUserService_Login_PasswordTooLong(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	_, err := userService.Login("user01", "VeryLongPassword123!")

	// Assert
	if err == nil {
		t.Error("Expected error for password too long (> 20 chars)")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

func TestUserService_Login_PasswordNoUppercase(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	_, err := userService.Login("user01", "lowercase1!")

	// Assert
	if err == nil {
		t.Error("Expected error for password without uppercase")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

func TestUserService_Login_PasswordNoNumber(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	_, err := userService.Login("user01", "NoNumber!")

	// Assert
	if err == nil {
		t.Error("Expected error for password without number")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

func TestUserService_Login_PasswordNoSpecial(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	_, err := userService.Login("user01", "NoSpecial123")

	// Assert
	if err == nil {
		t.Error("Expected error for password without special character")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

// ============================================================================
// REGISTER TESTS
// ============================================================================

func TestUserService_Register_Success(t *testing.T) {
	// Arrange
	userService, mockRepo := setupTestService()

	// Act
	err := userService.Register("user01", "Test@12345")

	// Assert
	if err != nil {
		t.Errorf("Expected successful registration, got error: %v", err)
	}

	// Verify user was created
	user, err := mockRepo.FindByUsername("user01")
	if err != nil {
		t.Error("Expected user to exist in repository")
	}
	if user == nil {
		t.Fatal("User should not be nil")
	}
	if user.Username != "user01" {
		t.Errorf("Expected username 'user01', got '%s'", user.Username)
	}
}

func TestUserService_Register_DuplicateUsername(t *testing.T) {
	// Arrange
	userService, mockRepo := setupTestService()
	createTestUserInRepo(t, mockRepo, "user01", "Test@12345")

	// Act
	err := userService.Register("user01", "Another@123")

	// Assert
	if err == nil {
		t.Error("Expected error for duplicate username")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "already exists") {
		t.Errorf("Expected 'already exists' error, got: %v", err)
	}
}

// Username validation tests for registration
func TestUserService_Register_UsernameTooShort(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	err := userService.Register("usr", "Test@12345")

	// Assert
	if err == nil {
		t.Error("Expected error for username too short")
	}
	if !strings.Contains(err.Error(), "username validation failed") {
		t.Errorf("Expected username validation error, got: %v", err)
	}
}

func TestUserService_Register_UsernameTooLong(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	err := userService.Register("verylonguser", "Test@12345")

	// Assert
	if err == nil {
		t.Error("Expected error for username too long")
	}
	if !strings.Contains(err.Error(), "username validation failed") {
		t.Errorf("Expected username validation error, got: %v", err)
	}
}

// Password validation tests for registration
func TestUserService_Register_PasswordTooShort(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	err := userService.Register("user01", "Short1!")

	// Assert
	if err == nil {
		t.Error("Expected error for password too short")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

func TestUserService_Register_PasswordTooLong(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	err := userService.Register("user01", "VeryLongPassword123!")

	// Assert
	if err == nil {
		t.Error("Expected error for password too long")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

func TestUserService_Register_PasswordNoUppercase(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	err := userService.Register("user01", "lowercase1!")

	// Assert
	if err == nil {
		t.Error("Expected error for password without uppercase")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

func TestUserService_Register_PasswordNoNumber(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	err := userService.Register("user01", "NoNumber!")

	// Assert
	if err == nil {
		t.Error("Expected error for password without number")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

func TestUserService_Register_PasswordNoSpecial(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()

	// Act
	err := userService.Register("user01", "NoSpecial123")

	// Assert
	if err == nil {
		t.Error("Expected error for password without special character")
	}
	if !strings.Contains(err.Error(), "password validation failed") {
		t.Errorf("Expected password validation error, got: %v", err)
	}
}

// ============================================================================
// GET USER BY ID TESTS
// ============================================================================

func TestUserService_GetUserByID_Success(t *testing.T) {
	// Arrange
	userService, mockRepo := setupTestService()
	testUser := createTestUserInRepo(t, mockRepo, "findme", "Test@12345")

	// Act
	foundUser, err := userService.GetUserByID(testUser.ID)

	// Assert
	if err != nil {
		t.Errorf("Expected to find user, got error: %v", err)
	}
	if foundUser.Username != "findme" {
		t.Errorf("Expected username 'findme', got '%s'", foundUser.Username)
	}
	if foundUser.ID != testUser.ID {
		t.Errorf("Expected ID %v, got %v", testUser.ID, foundUser.ID)
	}
}

func TestUserService_GetUserByID_NotFound(t *testing.T) {
	// Arrange
	userService, _ := setupTestService()
	randomID := uuid.New()

	// Act
	_, err := userService.GetUserByID(randomID)

	// Assert
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}
