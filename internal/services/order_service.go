package services

import (
	"errors"
	"fmt"
	"math"

	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
	"gorm.io/gorm"
)

type OrderService struct {
	db *gorm.DB
}

// nolint directives: issues
var _OrderServiceInterface = (*OrderService)(nil)

func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{db: db}
}

func (o *OrderService) CreateOrder(userID uint) (*dto.OrderResponse, error) {
	var orderResponse *dto.OrderResponse

	err := o.db.Transaction(func(tx *gorm.DB) error {
		var cart models.Cart
		if err := tx.Preload("CartItems.Product").Where("user_id = ?", userID).First(&cart).Error; err != nil {
			return errors.New("cart not found")
		}
		if len(cart.CartItems) == 0 {
			return errors.New("no cart items")
		}

		var totalAmount float64
		var orderItems []models.OrderItem

		for i := range cart.CartItems {
			cartItem := &cart.CartItems[i]

			if uint(cartItem.Product.Stock) < cartItem.Quantity {
				return fmt.Errorf("not enough stock for product: %s", cartItem.Product.Name)
			}
			totalAmount += float64(cartItem.Quantity) * cartItem.Product.Price
			orderItems = append(orderItems, models.OrderItem{
				ProductID: cartItem.ProductID,
				Quantity:  cartItem.Quantity,
				Price:     cartItem.Product.Price,
			})

			cartItem.Product.Stock -= int(cartItem.Quantity)
			if err := tx.Save(&cartItem.Product).Error; err != nil {
				return errors.New("failed to save product")
			}
		}
		order := models.Order{
			UserID:      userID,
			Status:      models.OrderStatusPending,
			TotalAmount: totalAmount,
			OrderItems:  orderItems,
		}
		if err := tx.Create(&order).Error; err != nil {
			return errors.New("failed to save order")
		}
		if err := tx.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
			return errors.New("failed to delete cart item")
		}

		response, err := o.getOrderResponse(order.ID, tx)

		if err != nil {
			return errors.New("failed to get order response")
		}

		orderResponse = response

		return nil

	})

	if err != nil {
		return nil, err
	}
	return orderResponse, nil
}

func (o *OrderService) convertToOrderResponse(order *models.Order) dto.OrderResponse {
	orderItems := make([]dto.OrderItemResponse, len(order.OrderItems))
	for i := range order.OrderItems {
		item := order.OrderItems[i]
		orderItems[i] = dto.OrderItemResponse{
			ID: item.ID,
			Product: dto.ProductResponse{
				ID:          item.ProductID,
				Name:        item.Product.Name,
				Price:       item.Product.Price,
				Stock:       item.Product.Stock,
				SKU:         item.Product.SKU,
				Description: item.Product.Description,
				IsActive:    item.Product.IsActive,
				CategoryID:  item.Product.CategoryID,
				Category: dto.CategoryResponse{
					Name:        item.Product.Category.Name,
					ID:          item.Product.Category.ID,
					Description: item.Product.Category.Description,
					IsActive:    item.Product.Category.IsActive,
				},
			},
			Quantity:  int(item.Quantity),
			Price:     item.Price,
			CreatedAt: item.CreatedAt,
		}
	}
	return dto.OrderResponse{
		ID:          order.ID,
		OrderItems:  orderItems,
		UserID:      order.UserID,
		Status:      string(order.Status),
		TotalAmount: order.TotalAmount,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
	}
}

func (o *OrderService) getOrderResponse(orderID uint, tx *gorm.DB) (*dto.OrderResponse, error) {
	var order models.Order
	if err := tx.Preload("OrderItems.Product.Category").First(&order, "id = ?", orderID).Error; err != nil {
		return nil, errors.New("order not found")
	}
	response := o.convertToOrderResponse(&order)
	return &response, nil
}

func (o *OrderService) GetOrders(userID uint, page, limit int) ([]dto.OrderResponse, *utils.PeginationMeta, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit
	var orders []models.Order
	var totalNumberOfItem int64
	o.db.Where("user_id = ?", userID).Find(&orders).Count(&totalNumberOfItem)
	if err := o.db.Preload("OrderItems.Product.Category").
		Where("user_id = ?", userID).
		Offset(offset).
		Limit(limit).
		Find(&orders).Error; err != nil {
		return nil, nil, errors.New("failed to find orders")
	}
	response := make([]dto.OrderResponse, len(orders))
	for i := range orders {
		order := orders[i]
		response[i] = o.convertToOrderResponse(&order)
	}
	totalPage := int(math.Ceil(float64(totalNumberOfItem) / float64(limit)))
	meta := &utils.PeginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      totalNumberOfItem,
		TotalPages: totalPage,
	}
	return response, meta, nil
}

func (o *OrderService) GetOrder(userID, orderID uint) (*dto.OrderResponse, error) {
	var order models.Order
	if err := o.db.Preload("OrderItems.Product.Category").
		Where("user_id = ? AND id = ?", userID, orderID).First(&order).Error; err != nil {
		return nil, errors.New("order not found")
	}
	response := o.convertToOrderResponse(&order)
	return &response, nil
}
