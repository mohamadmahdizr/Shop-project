package repositories

import (
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

type ProductWithRank struct {
	models.Product
	Rank float32 `gorm:"column:rank"`
}

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (p *ProductRepository) CreateCategory(category *models.Category) (*models.Category, error) {
	err := p.db.Omit("is_active").Create(&category).Error
	if err != nil {
		return nil, err
	}
	return category, nil
}

func (p *ProductRepository) GetCategories() ([]models.Category, error) {
	var categories []models.Category
	err := p.db.Where("is_active = ?", true).Find(&categories).Error
	if err != nil {
		return nil, err
	}
	return categories, nil
}

func (p *ProductRepository) GetCategoryByID(id uint) (*models.Category, error) {
	var category models.Category
	err := p.db.Where("id = ?", id).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (p *ProductRepository) UpdateCategory(category *models.Category) (*models.Category, error) {
	err := p.db.Save(&category).Error
	if err != nil {
		return nil, err
	}
	return category, nil
}

func (p *ProductRepository) DeleteCategory(id uint) error {
	return p.db.Delete(&models.Category{}, id).Error
}

func (p *ProductRepository) CreateProduct(product *models.Product) (*models.Product, error) {
	err := p.db.Omit("is_active").Create(&product).Error
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (p *ProductRepository) GetProduct(id uint) (*models.Product, error) {
	var product models.Product
	err := p.db.Preload("Category").Preload("Images").
		Where("id = ?", id).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (p *ProductRepository) UpdateProduct(product *models.Product) error {
	return p.db.Save(product).Error
}

func (p *ProductRepository) UpdateProductWithTx(tx *gorm.DB, product *models.Product) error {
	return tx.Save(product).Error
}

func (p *ProductRepository) DeleteProduct(id uint) error {
	return p.db.Delete(&models.Product{}, id).Error
}

func (p *ProductRepository) GetProductImageCount(id uint) (int64, error) {
	var count int64
	err := p.db.Model(&models.ProductImage{}).Where("id = ?", id).Count(&count)
	if err != nil {
		return 0, nil
	}
	return count, nil
}

func (p *ProductRepository) CreateProductImage(img *models.ProductImage) error {
	err := p.db.Omit("is_active").Create(&img).Error
	if err != nil {
		return err
	}
	return nil
}

func (p *ProductRepository) InitializeQuery(q string) *gorm.DB {
	return p.db.Model(&models.Product{}).
		Select("products.*, ts_rank(search_vector, plainto_tsquery('english' , ?)) as rank", q).
		Where("search_vector @@ plainto_tsquery('english' , ?)", q).
		Where("is_active = ?", true)
}

func (p *ProductRepository) SearchByMinPrice(db *gorm.DB, minPrice float64) *gorm.DB {
	return db.Where("price>?", minPrice)
}

func (p *ProductRepository) SearchByMaxPrice(db *gorm.DB, maxPrice float64) *gorm.DB {
	return db.Where("price<?", maxPrice)
}

func (p *ProductRepository) SearchByCategoryID(db *gorm.DB, categoryID uint) *gorm.DB {
	return db.Where("category_id = ?", categoryID)
}

func (p *ProductRepository) GetCount(db *gorm.DB) int64 {
	var count int64
	err := db.Count(&count).Error
	if err != nil {
		return 0
	}
	return count
}

func (p *ProductRepository) SearchResult(db *gorm.DB, offset, limit int) ([]ProductWithRank, error) {
	var data []ProductWithRank
	err := db.Order("rank DESC , created_at DESC").
		Preload("Category").
		Preload("Images").
		Offset(offset).
		Limit(limit).
		Find(&data).
		Error
	if err != nil {
		return nil, err
	}
	return data, err
}

func (p *ProductRepository) GetProducts(limit, offset int) ([]models.Product, error) {
	var products []models.Product
	err := p.db.Preload("Category").Preload("Images").
		Where("is_active = ?", true).
		Offset(offset).Limit(limit).Find(&products).Error
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (p *ProductRepository) GetProductsCount() (int64, error) {
	var count int64
	err := p.db.Where("is_active = ?", true).Count(&count)
	if err != nil {
		return 0, nil
	}
	return count, nil
}
