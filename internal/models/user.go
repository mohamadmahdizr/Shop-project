// Package models Provides user models
package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" Gorm:"primary_key"`
	Email     string         `json:"email" Gorm:"uniqueIndex;not null"`
	Password  string         `json:"-" Gorm:"not null"`
	FirstName string         `json:"first_name" Gorm:"not null"`
	LastName  string         `json:"last_name" Gorm:"not null"`
	Phone     string         `json:"phone"`
	IsActive  bool           `json:"is_active" Gorm:"default:true"`
	Role      UserRole       `json:"role" Gorm:"default:customer"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" Gorm:"index"`

	RefreshTokens []RefreshToken `json:"-"`
	Orders        []Order        `json:"-"`
	Cart          Cart           `json:"-"`
}

type UserRole string

const (
	UserRoleAdmin    UserRole = "admin"
	UserRoleCustomer UserRole = "customer"
)

type RefreshToken struct {
	ID        uint           `json:"id" Gorm:"primary_key"`
	UserID    uint           `json:"user_id" Gorm:"not null"`
	Token     string         `json:"token" Gorm:"unique index;not null"`
	ExpiresAt time.Time      `json:"expires_at" Gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" Gorm:"index"`

	User User `json:"-"`
}
