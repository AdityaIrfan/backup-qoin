package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents the users table
type User struct {
	ID            uuid.UUID      `gorm:"type;primary_key" json:"id"`
	Username      string         `gorm:"type:varchar(25);not null;unique" json:"username"`
	PasswordHash  string         `gorm:"type:varchar(100);not null" json:"-"`
	PasswordSalt  string         `gorm:"type:varchar(100);not null" json:"-"`
	CreatedAt     time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName specifies the table name for User model
func (User) TableName() string {
	return "users"
}
