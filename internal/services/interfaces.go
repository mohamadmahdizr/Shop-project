package services

import (
	"mime/multipart"

	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
	"gorm.io/gorm"
)

type AuthServiceInterface interface {
	Register(req *dto.RegisterRequest) (*dto.AuthResponse, error)
	Login(request *dto.LoginRequest) (*dto.AuthResponse, error)
	RefreshToken(req *dto.RefreshTokenRequest) (*dto.AuthResponse, error)
	Logout(refreshToken string) error
	generateAuthResponse(user *models.User) (*dto.AuthResponse, error)
}

type UserServiceInterface interface {
	GetProfile(userID uint) (*dto.UserResponse, error)
	UpdateProfile(userID uint, req *dto.UpdateProfileRequest) (*dto.UserResponse, error)
}

type CartServiceInterface interface {
	DeleteCartItem(userID, itemID uint) error
	UpdateCartItem(userID, itemID uint, req *dto.UpdateCartItemRequest) (*dto.CartResponse, error)
	AddToCart(userID uint, req *dto.AddToCartRequest) (*dto.CartResponse, error)
	GetCart(userID uint) (*dto.CartResponse, error)
}

type OrderServiceInterface interface {
	GetOrder(userID, orderID uint) (*dto.OrderResponse, error)

	GetOrders(userID uint, page, limit int) ([]dto.OrderResponse, *utils.PeginationMeta, error)

	getOrderResponse(orderID uint, tx *gorm.DB) (*dto.OrderResponse, error)

	CreateOrder(userID uint) (*dto.OrderResponse, error)
}

type ProductServicesInterface interface {
	AddProductImages(productID uint, url, altText string) error

	DeleteProduct(id uint) error

	UpdateProduct(id uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error)

	GetProducts(page, limit int) ([]dto.ProductResponse, *utils.PeginationMeta, error)

	GetProduct(id uint) (*dto.ProductResponse, error)

	CreateProduct(req *dto.CreateProductRequest) (*dto.ProductResponse, error)

	DeleteCategory(id uint) error

	UpdateCategory(id uint, req *dto.UpdateCategoryRequest) (*dto.CategoryResponse, error)

	GetCategory() ([]dto.CategoryResponse, error)

	CreateCategory(req *dto.CreateCategoryRequest) (*dto.CategoryResponse, error)

	SearchProduct(req *dto.SearchProductsRequest) ([]dto.ProductSearchResult, *utils.PeginationMeta, error)
}

type UploadServiceInterface interface {
	UploadProductImage(file *multipart.FileHeader, productID uint) (string, error)
}
