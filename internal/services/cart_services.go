package services

import (
	"errors"

	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

type CartService struct {
	db *gorm.DB
}

// nolint directives: issues
var _CartServiceInterface = (*CartService)(nil)

func NewCartService(db *gorm.DB) *CartService {
	return &CartService{
		db: db,
	}
}

func (c *CartService) GetCart(userID uint) (*dto.CartResponse, error) {
	var cart models.Cart
	if err := c.db.Preload("CartItems.Product.Category").
		Preload("CartItems.Product.Images").
		Where("user_id = ?", userID).First(&cart).Error; err != nil {
		return nil, err
	}
	return c.convertToCartResponse(&cart), nil
}

func (c *CartService) AddToCart(userID uint, req *dto.AddToCartRequest) (*dto.CartResponse, error) {
	var product models.Product
	if err := c.db.Where("id = ?", req.ProductID).First(&product).Error; err != nil {
		return nil, errors.New("product not found")
	}

	if int(req.Quantity) > product.Stock {
		return nil, errors.New("quantity is greater than stock")
	}

	var cart models.Cart
	if err := c.db.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		cart = models.Cart{
			UserID: userID,
		}
		if err := c.db.Create(&cart).Error; err != nil {
			return nil, errors.New("could not create a cart")
		}
	}

	var cartItem models.CartItem
	if err := c.db.Where("cart_id = ? AND product_id = ?", cart.ID, product.ID).First(&cartItem).Error; err != nil {
		cartItem = models.CartItem{
			ProductID: req.ProductID,
			Quantity:  req.Quantity,
			CartID:    cart.ID,
		}
		if err := c.db.Create(&cartItem).Error; err != nil {
			return nil, errors.New("could not create a cartItem")
		}
		return c.GetCart(userID)
	}
	cartItem.Quantity += req.Quantity
	if int(cartItem.Quantity) > product.Stock {
		return nil, errors.New("quantity is greater than stock")
	}
	if err := c.db.Save(&cartItem).Error; err != nil {
		return nil, errors.New("could not update a cartItem")
	}
	return c.GetCart(userID)
}

func (c *CartService) UpdateCartItem(userID, itemID uint, req *dto.UpdateCartItemRequest) (*dto.CartResponse, error) {
	var cartItems models.CartItem
	if err := c.db.Joins("JOIN carts ON cart_items.cart_id = carts.id").
		Where("cart_items.id = ? AND carts.user_id = ?", itemID, userID).
		First(&cartItems).Error; err != nil {
		return nil, errors.New("could not find a cartItem")
	}
	var product models.Product
	if err := c.db.Find(&product, cartItems.ProductID).Error; err != nil {
		return nil, errors.New("could not find a product")
	}

	if req.Quantity > product.Stock {
		return nil, errors.New("quantity is greater than stock")
	}
	cartItems.Quantity = uint(req.Quantity)
	if err := c.db.Save(&cartItems).Error; err != nil {
		return nil, errors.New("could not update a cartItem")
	}
	return c.GetCart(userID)
}

func (c *CartService) DeleteCartItem(userID, itemID uint) error {
	return c.db.Joins("JOIN carts ON cart_items.cart_id = carts.id").
		Where("cart_items.id = ? AND carts.user_id = ?", itemID, userID).
		Delete(&models.CartItem{}).Error
}

func (c *CartService) convertToCartResponse(cart *models.Cart) *dto.CartResponse {
	cartItems := make([]dto.CartItemResponse, len(cart.CartItems))
	var total float64
	for i := range cart.CartItems {
		subtotal := float64(cart.CartItems[i].Quantity) * cart.CartItems[i].Product.Price
		total += subtotal

		cartItems[i] = dto.CartItemResponse{
			ID: cart.CartItems[i].ID,
			Product: dto.ProductResponse{
				ID:          cart.CartItems[i].Product.ID,
				Name:        cart.CartItems[i].Product.Name,
				Price:       cart.CartItems[i].Product.Price,
				Description: cart.CartItems[i].Product.Description,
				Stock:       cart.CartItems[i].Product.Stock,
				SKU:         cart.CartItems[i].Product.SKU,
				IsActive:    cart.CartItems[i].Product.IsActive,
				CategoryID:  cart.CartItems[i].Product.CategoryID,

				Category: dto.CategoryResponse{
					ID:          cart.CartItems[i].Product.Category.ID,
					Name:        cart.CartItems[i].Product.Category.Name,
					Description: cart.CartItems[i].Product.Category.Description,
					IsActive:    cart.CartItems[i].Product.Category.IsActive,
				},
			},
			Quantity:  cart.CartItems[i].Quantity,
			Subtotal:  subtotal,
			CreatedAt: cart.CartItems[i].CreatedAt,
			UpdatedAt: cart.CartItems[i].UpdatedAt,
		}

	}

	return &dto.CartResponse{
		Total:     total,
		CartItems: cartItems,
		ID:        cart.ID,
		UserID:    cart.UserID,
		CreatedAt: cart.CreatedAt,
	}
}
