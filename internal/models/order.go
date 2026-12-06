// Package models provides models for Order
package models

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	ID          uint           `json:"id" Gorm:"primary_key"`
	UserID      uint           `json:"user_id" Gorm:"not null"`
	Status      OrderStatus    `json:"status" Gorm:"default:pending"`
	TotalAmount float64        `json:"total_amount" Gorm:"not null"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" Gorm:"index"`

	User       User        `json:"-"`
	OrderItems []OrderItem `json:"order_items"`
}

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusCancelled OrderStatus = "cancelled"
	OrderStatusDelivered OrderStatus = "delivered"
)

type OrderItem struct {
	ID        uint           `json:"id" Gorm:"primary_key"`
	OrderID   uint           `json:"order_id" Gorm:"not null"`
	ProductID uint           `json:"product_id" Gorm:"not null"`
	Quantity  uint           `json:"quantity" Gorm:"not null"`
	Price     float64        `json:"price" Gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" Gorm:"index"`

	Order   Order   `json:"-"`
	Product Product `json:"product"`
}

type Cart struct {
	ID        uint           `json:"id" Gorm:"primary_key"`
	UserID    uint           `json:"user_id" Gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" Gorm:"index"`

	CartItems []CartItem `json:"cart_items"`
}

type CartItem struct {
	ID        uint           `json:"id" Gorm:"primary_key"`
	ProductID uint           `json:"product_id" Gorm:"not null"`
	CartID    uint           `json:"cart_id" Gorm:"not null"`
	Quantity  uint           `json:"quantity" Gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" Gorm:"index"`
	UpdatedAt time.Time      `json:"updated_at"`

	Cart    Cart    `json:"-"`
	Product Product `json:"product"`
}
