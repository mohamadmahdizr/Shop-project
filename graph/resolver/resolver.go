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
	productService *services.ProductServices
	orderService   *services.OrderService
	userService    *services.UserService
	cartService    *services.CartService
}

func NewResolver(authService *services.AuthService, productService *services.ProductServices,
	orderService *services.OrderService, userService *services.UserService,
	cartService *services.CartService) *Resolver {
	return &Resolver{
		authService:    authService,
		productService: productService,
		orderService:   orderService,
		userService:    userService,
		cartService:    cartService,
	}
}

func (r *Resolver) ParseID(id string) (uint, error) {
	uID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(uID), nil
}
