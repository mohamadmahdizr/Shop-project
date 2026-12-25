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
	return nil, nil
}
func (cr *CartRepository) Create(cart *models.Cart) error {
	return nil
}
func (cr *CartRepository) Update(cart *models.Cart) error {
	return nil
}
func (cr *CartRepository) Delete(id uint) error {
	return nil
}
