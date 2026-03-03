package helpers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// GenerateSalt generates a random salt
func GenerateSalt() (string, error) {
	salt := make([]byte, 32)
	_, err := rand.Read(salt)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(salt), nil
}

// HashPassword creates a hash from password and salt
func HashPassword(password, salt string) string {
	hash := sha256.New()
	hash.Write([]byte(password + salt))
	return hex.EncodeToString(hash.Sum(nil))
}

// ValidatePassword validates a password against a hash and salt
func ValidatePassword(password, salt, hash string) bool {
	passwordHash := HashPassword(password, salt)
	return passwordHash == hash
}

// ValidatePasswordRequirements validates password requirements
func ValidatePasswordRequirements(password string) []string {
	var errors []string

	if len(password) < 10 {
		errors = append(errors, "password must be at least 10 characters long")
	}

	if len(password) > 20 {
		errors = append(errors, "password must be at most 20 characters long")
	}

	hasUpper := false
	hasNumber := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= '0' && char <= '9':
			hasNumber = true
		case char >= '!' && char <= '/', char >= ':' && char <= '@', char >= '[' && char <= '`', char >= '{' && char <= '~':
			hasSpecial = true
		}
	}

	if !hasUpper {
		errors = append(errors, "password must contain at least one uppercase letter")
	}

	if !hasNumber {
		errors = append(errors, "password must contain at least one number")
	}

	if !hasSpecial {
		errors = append(errors, "password must contain at least one special character")
	}

	return errors
}

// ValidateUsernameRequirements validates username requirements
func ValidateUsernameRequirements(username string) []string {
	var errors []string

	if len(username) < 10 {
		errors = append(errors, "username must be at least 10 characters long")
	}

	if len(username) > 100 {
		errors = append(errors, "username must be at most 100 characters long")
	}

	return errors
}
