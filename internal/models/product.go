// Package models Provides models for products
package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID          uint           `json:"id" Gorm:"primary_key"`
	Name        string         `json:"name" Gorm:"not null"`
	Description string         `json:"description"`
	IsActive    bool           `json:"isActive" Gorm:"default:true"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" Gorm:"index"`

	Products []Product `json:"-"`
}

type Product struct {
	ID          uint           `json:"id" Gorm:"primary_key"`
	CategoryID  uint           `json:"category_id" Gorm:"not null"`
	Name        string         `json:"name" Gorm:"not null"`
	Description string         `json:"description"`
	Price       float64        `json:"price" Gorm:"not null"`
	Stock       int            `json:"stock" Gorm:"not null;default:0"`
	SKU         string         `json:"sku" Gorm:"unique index;not null"`
	IsActive    bool           `json:"is_active" Gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" Gorm:"index"`

	Category   Category       `json:"category"`
	Images     []ProductImage `json:"images"`
	OrderItems []OrderItem    `json:"-"`
	CartItems  []CartItem     `json:"-"`
}

type ProductImage struct {
	ID        uint           `json:"id" Gorm:"primary_key"`
	ProductID uint           `json:"product_id" Gorm:"not null"`
	URL       string         `json:"url" Gorm:"not null"`
	AltText   string         `json:"alt_text"`
	IsPrimary bool           `json:"is_primary" Gorm:"default:false"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" Gorm:"index"`

	Product Product `json:"-"`
}
