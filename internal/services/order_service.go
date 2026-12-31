package services

import (
	"errors"
	"fmt"
	"math"

	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"github.com/mohamadmahdizr/RestAPIProject/internal/repositories"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
	"gorm.io/gorm"
)

type OrderService struct {
	db           *gorm.DB
	orderRepo    repositories.OrderRepository
	cartRepo     repositories.CartRepositoryInterface
	productRepo  repositories.ProductRepositoryInterface
}

var _OrderServiceInterface = (*OrderService)(nil)

func NewOrderService(
	db *gorm.DB,
	orderRepo repositories.OrderRepository,
	cartRepo repositories.CartRepositoryInterface,
	productRepo repositories.ProductRepositoryInterface,
) *OrderService {
	return &OrderService{
		db:          db,
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (o *OrderService) CreateOrder(userID uint) (*dto.OrderResponse, error) {
	var orderResponse *dto.OrderResponse

	err := o.db.Transaction(func(tx *gorm.DB) error {
		// 1. Get cart with items
		cart, err := o.cartRepo.GetWithItems(tx, userID)
		if err != nil {
			return errors.New("cart not found")
		}
		if len(cart.CartItems) == 0 {
			return errors.New("no cart items")
		}

		// 2. Validate stock & build order items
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

			// 3. Decrement product stock
			cartItem.Product.Stock -= int(cartItem.Quantity)
			if err := o.productRepo.UpdateProductWithTx(tx, &cartItem.Product); err != nil {
				return errors.New("failed to update product stock")
			}
		}

		// 4. Create order
		order := models.Order{
			UserID:      userID,
			Status:      models.OrderStatusPending,
			TotalAmount: totalAmount,
			OrderItems:  orderItems,
		}
		if err := o.orderRepo.Create(tx, &order); err != nil {
			return errors.New("failed to create order")
		}

		// 5. Create order items
		if err := o.orderRepo.CreateItems(tx, orderItems); err != nil {
			return errors.New("failed to create order items")
		}

		// 6. Clear cart
		if err := o.cartRepo.ClearItems(tx, cart.ID); err != nil {
			return errors.New("failed to clear cart")
		}

		// 7. Load full order with relations for response
		fullOrder, err := o.orderRepo.GetByID(tx, order.ID)
		if err != nil {
			return errors.New("failed to get created order")
		}

		response := o.convertToOrderResponse(fullOrder)
		orderResponse = &response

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
				ID:          item.Product.ID,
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

	orders, total, err := o.orderRepo.GetByUserID(o.db, userID, limit, offset)
	if err != nil {
		return nil, nil, errors.New("failed to find orders")
	}

	response := make([]dto.OrderResponse, len(orders))
	for i := range orders {
		response[i] = o.convertToOrderResponse(&orders[i])
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	meta := &utils.PeginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
	return response, meta, nil
}

func (o *OrderService) GetOrder(userID, orderID uint) (*dto.OrderResponse, error) {
	order, err := o.orderRepo.GetByID(o.db, orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}
	if order.UserID != userID {
		return nil, errors.New("order not found")
	}
	response := o.convertToOrderResponse(order)
	return &response, nil
}

func (o *OrderService) UpdateOrderStatus(orderID uint, status models.OrderStatus) error {
	return o.orderRepo.UpdateStatus(o.db, orderID, status)
}