package repository

import (
	"backend/helpers"
	"backend/models"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Auto migrate
	err = db.AutoMigrate(&models.User{})
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return db
}

func createTestUser(t *testing.T, db *gorm.DB, username, password string) *models.User {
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

	err = db.Create(user).Error
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	return user
}

func TestNewUserRepository(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	if repo == nil {
		t.Error("Expected non-nil repository")
	}
}

func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	salt, err := helpers.GenerateSalt()
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	hash := helpers.HashPassword("Test@12345", salt)

	user := &models.User{
		ID:           uuid.New(),
		Username:     "testuser",
		PasswordHash: hash,
		PasswordSalt: salt,
	}

	err = repo.Create(user)
	if err != nil {
		t.Errorf("Failed to create user: %v", err)
	}

	// Verify user was created
	var count int64
	db.Model(&models.User{}).Where("username = ?", "testuser").Count(&count)
	if count != 1 {
		t.Errorf("Expected 1 user, got %d", count)
	}
}

func TestUserRepository_Create_DuplicateUsername(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	// Create first user
	createTestUser(t, db, "duplicate", "Test@12345")

	// Try to create second user with same username
	salt, err := helpers.GenerateSalt()
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	hash := helpers.HashPassword("Another@1", salt)

	user2 := &models.User{
		ID:           uuid.New(),
		Username:     "duplicate",
		PasswordHash: hash,
		PasswordSalt: salt,
	}

	err = repo.Create(user2)
	if err == nil {
		t.Error("Expected error when creating duplicate username")
	}
}

func TestUserRepository_FindByUsername(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	// Create test user
	testUser := createTestUser(t, db, "finduser", "Test@12345")

	// Find user
	foundUser, err := repo.FindByUsername("finduser")
	if err != nil {
		t.Errorf("Failed to find user: %v", err)
	}

	if foundUser.Username != "finduser" {
		t.Errorf("Expected username 'finduser', got '%s'", foundUser.Username)
	}

	if foundUser.ID != testUser.ID {
		t.Errorf("Expected ID %v, got %v", testUser.ID, foundUser.ID)
	}
}

func TestUserRepository_FindByUsername_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	// Try to find non-existent user
	_, err := repo.FindByUsername("nonexistent")
	if err == nil {
		t.Error("Expected error when finding non-existent user")
	}
}

func TestUserRepository_FindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	// Create test user
	testUser := createTestUser(t, db, "iduser", "Test@12345")

	// Find user by ID
	foundUser, err := repo.FindByID(testUser.ID)
	if err != nil {
		t.Errorf("Failed to find user by ID: %v", err)
	}

	if foundUser.Username != "iduser" {
		t.Errorf("Expected username 'iduser', got '%s'", foundUser.Username)
	}

	if foundUser.ID != testUser.ID {
		t.Errorf("Expected ID %v, got %v", testUser.ID, foundUser.ID)
	}
}

func TestUserRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	// Try to find non-existent user by ID
	randomID := uuid.New()
	_, err := repo.FindByID(randomID)
	if err == nil {
		t.Error("Expected error when finding non-existent user by ID")
	}
}
