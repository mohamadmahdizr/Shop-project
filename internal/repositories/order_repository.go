package repositories

import (
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

// OrderRepository defines data access for orders
type OrderRepository interface {
	Create(tx *gorm.DB, order *models.Order) error
	CreateItems(tx *gorm.DB, items []models.OrderItem) error
	GetByID(tx *gorm.DB, id uint) (*models.Order, error)
	GetByUserID(tx *gorm.DB, userID uint, limit, offset int) ([]models.Order, int64, error)
	UpdateStatus(tx *gorm.DB, id uint, status models.OrderStatus) error
}

type orderRepositoryImpl struct{}

func NewOrderRepository() OrderRepository {
	return &orderRepositoryImpl{}
}

func (r *orderRepositoryImpl) Create(tx *gorm.DB, order *models.Order) error {
	return tx.Create(order).Error
}

func (r *orderRepositoryImpl) CreateItems(tx *gorm.DB, items []models.OrderItem) error {
	if len(items) == 0 {
		return nil
	}
	return tx.Create(&items).Error
}

func (r *orderRepositoryImpl) GetByID(tx *gorm.DB, id uint) (*models.Order, error) {
	var order models.Order
	err := tx.Preload("OrderItems.Product.Category").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepositoryImpl) GetByUserID(tx *gorm.DB, userID uint, limit, offset int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	db := tx.Model(&models.Order{}).Where("user_id = ?", userID)

	// Count total
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Fetch paginated results
	err := db.Preload("OrderItems.Product.Category").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&orders).Error

	return orders, total, err
}

func (r *orderRepositoryImpl) UpdateStatus(tx *gorm.DB, id uint, status models.OrderStatus) error {
	return tx.Model(&models.Order{}).Where("id = ?", id).Update("status", status).Error
}