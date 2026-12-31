package repositories

import (
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

type UserRepositoryInterface interface {
	GetByEmail(email string) (*models.User, error)
	GetByID(id uint) (*models.User, error)
	GetByEmailAndActive(email string, isActive bool) (*models.User, error)
	Create(user *models.User) error
	Update(user *models.User) error
	Delete(id uint) error

	CreateRefreshToken(token *models.RefreshToken) error
	GetValidRefreshToken(token string) (*models.RefreshToken, error)
	DeleteRefreshToken(token string) error
	DeleteRefreshTokenByID(ID uint) error
}

type CartRepositoryInterface interface {
	GetByUserID(tx *gorm.DB, userID uint) (*models.Cart, error)
	GetWithItems(tx *gorm.DB, userID uint) (*models.Cart, error)
	GetByID(tx *gorm.DB, id uint) (*models.Cart, error)
	Create(cart *models.Cart) error
	CreateWithTx(tx *gorm.DB, cart *models.Cart) error
	ClearItems(tx *gorm.DB, cartID uint) error
	AddItem(tx *gorm.DB, item *models.CartItem) error
	UpdateItem(tx *gorm.DB, item *models.CartItem) error
	DeleteItem(tx *gorm.DB, itemID uint) error
	GetItem(tx *gorm.DB, itemID uint) (*models.CartItem, error)
}

type ProductRepositoryInterface interface {
	CreateCategory(category *models.Category) (*models.Category, error)
	GetCategories() ([]models.Category, error)
	GetCategoryByID(id uint) (*models.Category, error)
	UpdateCategory(category *models.Category) (*models.Category, error)
	DeleteCategory(id uint) error

	CreateProduct(product *models.Product) (*models.Product, error)
	GetProduct(id uint) (*models.Product, error)
	GetProducts(limit, offset int) ([]models.Product, error)
	GetProductsCount() (int64, error)
	UpdateProduct(product *models.Product) error
	UpdateProductWithTx(tx *gorm.DB, product *models.Product) error
	DeleteProduct(id uint) error

	CreateProductImage(product *models.ProductImage) error
	GetProductImageCount(id uint) (int64, error)

	InitializeQuery(q string) *gorm.DB
	SearchByCategoryID(db *gorm.DB, categoryID uint) *gorm.DB
	SearchByMinPrice(db *gorm.DB, minPrice float64) *gorm.DB
	SearchByMaxPrice(db *gorm.DB, maxPrice float64) *gorm.DB
	GetCount(*gorm.DB) int64
	SearchResult(db *gorm.DB, offset, limit int) ([]ProductWithRank, error)
}
