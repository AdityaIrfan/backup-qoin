package databases

import (
	"backend/helpers"
	"backend/models"
	"fmt"
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SeedUsers creates mock users for testing
func SeedUsers(db *gorm.DB) error {
	log.Println("Seeding mock users...")

	// Check if users already exist
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("Users already exist, skipping seed")
		return nil
	}

	// Define mock users with plain passwords
	mockUsers := []struct {
		Username string
		Password string
	}{
		{"user001", "Password1!"},
		{"user002", "Test@12345"},
		{"user003", "Secure99!"},
		{"admin01", "Admin@12345"},
		{"demo001", "Demo@12345"},
	}

	for _, mockUser := range mockUsers {
		// Generate salt and hash password
		salt, err := helpers.GenerateSalt()
		if err != nil {
			return fmt.Errorf("failed to generate salt for user %s: %w", mockUser.Username, err)
		}

		passwordHash := helpers.HashPassword(mockUser.Password, salt)

		// Create user
		user := models.User{
			ID:           uuid.New(),
			Username:     mockUser.Username,
			PasswordHash: passwordHash,
			PasswordSalt: salt,
		}

		if err := db.Create(&user).Error; err != nil {
			return fmt.Errorf("failed to create user %s: %w", mockUser.Username, err)
		}

		log.Printf("Created user: %s (password: %s)", mockUser.Username, mockUser.Password)
	}

	log.Printf("Successfully seeded %d users", len(mockUsers))
	return nil
}

// PrintSeedCredentials prints the seeded credentials for testing
func PrintSeedCredentials() {
	fmt.Println("\n======================================")
	fmt.Println("Mock User Credentials")
	fmt.Println("======================================")
	fmt.Println("You can use these credentials for testing:")
	fmt.Println("")
	fmt.Println("Username: user001 | Password: Password1!")
	fmt.Println("Username: user002 | Password: Test@12345")
	fmt.Println("Username: user003 | Password: Secure99!")
	fmt.Println("Username: admin01 | Password: Admin@12345")
	fmt.Println("Username: demo001 | Password: Demo@12345")
	fmt.Println("======================================")
	fmt.Println()
}
