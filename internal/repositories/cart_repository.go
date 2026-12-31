package repositories

import (
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

type cartRepositoryImpl struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepositoryInterface {
	return &cartRepositoryImpl{db: db}
}

func (r *cartRepositoryImpl) GetByUserID(tx *gorm.DB, userID uint) (*models.Cart, error) {
	var cart models.Cart
	err := tx.Where("user_id = ?", userID).First(&cart).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *cartRepositoryImpl) GetWithItems(tx *gorm.DB, userID uint) (*models.Cart, error) {
	var cart models.Cart
	err := tx.Preload("CartItems.Product").
		Where("user_id = ?", userID).
		First(&cart).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *cartRepositoryImpl) GetByID(tx *gorm.DB, id uint) (*models.Cart, error) {
	var cart models.Cart
	err := tx.Preload("CartItems.Product").First(&cart, id).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *cartRepositoryImpl) Create(cart *models.Cart) error {
	return r.db.Create(cart).Error
}

func (r *cartRepositoryImpl) CreateWithTx(tx *gorm.DB, cart *models.Cart) error {
	return tx.Create(cart).Error
}

func (r *cartRepositoryImpl) ClearItems(tx *gorm.DB, cartID uint) error {
	return tx.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error
}

func (r *cartRepositoryImpl) AddItem(tx *gorm.DB, item *models.CartItem) error {
	return tx.Create(item).Error
}

func (r *cartRepositoryImpl) UpdateItem(tx *gorm.DB, item *models.CartItem) error {
	return tx.Save(item).Error
}

func (r *cartRepositoryImpl) DeleteItem(tx *gorm.DB, itemID uint) error {
	return tx.Delete(&models.CartItem{}, itemID).Error
}

func (r *cartRepositoryImpl) GetItem(tx *gorm.DB, itemID uint) (*models.CartItem, error) {
	var item models.CartItem
	err := tx.Preload("Product").First(&item, itemID).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}