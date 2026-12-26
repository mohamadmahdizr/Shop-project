package repositories

import (
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

type CartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{
		db: db,
	}
}

func (cr *CartRepository) GetByUserID(userID int) (*models.Cart, error) {
	var cart models.Cart
	if err := cr.db.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		return nil, err
	}
	return &cart, nil
}
func (cr *CartRepository) Create(cart *models.Cart) error {
	return cr.db.Create(cart).Error
}
func (cr *CartRepository) Update(cart *models.Cart) error {
	return cr.db.Save(cart).Error
}
func (cr *CartRepository) Delete(id uint) error {
	return cr.db.Delete(&models.Cart{}, id).Error
}
