package resolver

import (
	"strconv"

	"github.com/mohamadmahdizr/RestAPIProject/internal/services"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	authService    *services.AuthService
	userService    *services.UserService
	productService *services.ProductServices
	orderService   *services.OrderService
	cartService    *services.CartService
}

func NewResolver(authService *services.AuthService, userService *services.UserService,
	productService *services.ProductServices, orderService *services.OrderService,
	cartService *services.CartService) *Resolver {
	return &Resolver{
		authService:    authService,
		userService:    userService,
		productService: productService,
		orderService:   orderService,
		cartService:    cartService,
	}
}

func (r *Resolver) ParseID(id string) (uint, error) {
	parsed, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(parsed), nil
}
