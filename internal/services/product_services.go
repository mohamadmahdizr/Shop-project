package services

import (
	"errors"
	"math"

	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type ProductServices struct {
	db  *gorm.DB
	log *zerolog.Logger
}

// nolint directives: issues
var _ProductServicesInterface = (*ProductServices)(nil)

func NewProductServices(db *gorm.DB, logInp *zerolog.Logger) *ProductServices {
	return &ProductServices{
		db:  db,
		log: logInp,
	}
}

func (p *ProductServices) CreateCategory(req *dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	category := models.Category{
		Name:        req.Name,
		Description: req.Description,
	}
	if err := p.db.Omit("is_active").Create(&category).Error; err != nil {
		return nil, errors.New("error creating Category")
	}
	return &dto.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		IsActive:    category.IsActive,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}, nil
}

func (p *ProductServices) GetCategory() ([]dto.CategoryResponse, error) {
	var category []models.Category
	if err := p.db.Where("is_active = ?", true).Find(&category).Error; err != nil {
		return nil, errors.New("error getting Categories")
	}

	response := make([]dto.CategoryResponse, len(category))
	for i := range category {
		response[i] = dto.CategoryResponse{
			ID:          category[i].ID,
			Name:        category[i].Name,
			Description: category[i].Description,
			IsActive:    category[i].IsActive,
			CreatedAt:   category[i].CreatedAt,
			UpdatedAt:   category[i].UpdatedAt,
		}
	}
	return response, nil
}

func (p *ProductServices) UpdateCategory(id uint, req *dto.UpdateCategoryRequest) (*dto.CategoryResponse, error) {
	var category models.Category
	if err := p.db.Where("id = ?", id).First(&category).Error; err != nil {
		return nil, errors.New("error finding Category")
	}
	category.Name = req.Name
	category.Description = req.Description
	if err := p.db.Save(&category).Error; err != nil {
		return nil, errors.New("error updating Category")
	}
	return &dto.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		IsActive:    category.IsActive,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}, nil
}

func (p *ProductServices) DeleteCategory(id uint) error {
	return p.db.Delete(&models.Category{}, id).Error
}

func (p *ProductServices) ConvertToProductResponse(product *models.Product) dto.ProductResponse {
	images := make([]dto.ProductImageResponse, len(product.Images))
	for i := range images {
		images[i] = dto.ProductImageResponse{
			ID:        product.Images[i].ID,
			URL:       product.Images[i].URL,
			AltText:   product.Images[i].AltText,
			IsPrimary: product.Images[i].IsPrimary,
			CreatedAt: product.Images[i].CreatedAt,
		}
	}
	return dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		SKU:         product.SKU,
		Stock:       product.Stock,
		IsActive:    product.IsActive,
		Images:      images,
		CategoryID:  product.CategoryID,
		Category: dto.CategoryResponse{
			ID:          product.Category.ID,
			Name:        product.Category.Name,
			Description: product.Category.Description,
			IsActive:    product.Category.IsActive,
			CreatedAt:   product.Category.CreatedAt,
			UpdatedAt:   product.Category.UpdatedAt,
		},
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
	}
}

func (p *ProductServices) CreateProduct(req *dto.CreateProductRequest) (*dto.ProductResponse, error) {
	product := models.Product{
		Name:        req.Name,
		Description: req.Description,
		SKU:         req.SKU,
		CategoryID:  req.CategoryID,
		Stock:       req.Stock,
		Price:       req.Price,
	}
	if err := p.db.Omit("is_active").Create(&product).Error; err != nil {
		return nil, errors.New("error creating Product")
	}
	return p.GetProduct(product.ID)
}

func (p *ProductServices) GetProduct(id uint) (*dto.ProductResponse, error) {
	var product models.Product
	if err := p.db.Preload("Category").Preload("Images").
		Where("id = ?", id).First(&product).Error; err != nil {
		return nil, errors.New("error getting Product")
	}
	response := p.ConvertToProductResponse(&product)
	return &response, nil
}

func (p *ProductServices) GetProducts(page, limit int) ([]dto.ProductResponse, *utils.PeginationMeta, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit
	var total int64
	var products []models.Product
	p.db.Where("is_active = ?", true).Count(&total)
	if err := p.db.Preload("Category").Preload("Images").
		Where("is_active = ?", true).
		Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, nil, errors.New("error getting Products")
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	paginationData := &utils.PeginationMeta{
		Total:      total,
		TotalPages: totalPages,
		Limit:      limit,
		Page:       page,
	}
	response := make([]dto.ProductResponse, len(products))
	for i := range products {
		response[i] = p.ConvertToProductResponse(&products[i])
	}
	return response, paginationData, nil
}

func (p *ProductServices) UpdateProduct(id uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	var product models.Product
	if err := p.db.Where("id = ?", id).First(&product).Error; err != nil {
		return nil, errors.New("error getting Product")
	}
	product.Name = req.Name
	product.Description = req.Description
	product.Stock = req.Stock
	product.CategoryID = req.CategoryID
	product.Price = req.Price
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}
	if err := p.db.Save(&product).Error; err != nil {
		return nil, errors.New("error updating Product")
	}
	return p.GetProduct(product.ID)
}

func (p *ProductServices) DeleteProduct(id uint) error {
	return p.db.Delete(&models.Product{}, id).Error
}

func (p *ProductServices) AddProductImages(productID uint, url, altText string) error {
	var count int64
	if err := p.db.Model(&models.ProductImage{}).Where("id = ?", productID).Count(&count).Error; err != nil {
		return err
	}
	img := models.ProductImage{
		ProductID: productID,
		URL:       url,
		AltText:   altText,
		IsPrimary: count == 0,
	}
	return p.db.Create(&img).Error
}

func (p *ProductServices) SearchProduct(req *dto.SearchProductsRequest) ([]dto.ProductSearchResult, *utils.PeginationMeta, error) {
	if req.Limit < 1 {
		req.Limit = 1
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	if req.Page < 1 {
		req.Page = 1
	}

	offset := (req.Page - 1) * req.Limit

	query := p.db.Model(&models.Product{}).
		Select("products.*, ts_rank(search_vector, plainto_tsquery('english' , ?)) as rank", req.Query).
		Where("search_vector @@ plainto_tsquery('english' , ?)", req.Query).
		Where("is_active = ?", true)
	if req.CategoryID != nil {
		query = query.Where("category_id = ?", req.CategoryID)
	}
	if req.MinPrice != nil {
		query = query.Where("price>?", req.MinPrice)
	}
	if req.MaxPrice != nil {
		query = query.Where("price<?", req.MaxPrice)
	}
	var total int64
	query.Count(&total)

	type productWithRank struct {
		models.Product
		Rank float32 `gorm:"column:rank"`
	}
	var productsWithRank []productWithRank
	if err := query.
		Order("rank DESC , created_at DESC").
		Preload("Category").
		Preload("Images").
		Offset(offset).
		Limit(req.Limit).
		Find(&productsWithRank).
		Error; err != nil {
		return nil, nil, errors.New("error searching Products")
	}

	results := make([]dto.ProductSearchResult, len(productsWithRank))
	for i := range productsWithRank {
		results[i] = dto.ProductSearchResult{
			ProductResponse: p.ConvertToProductResponse(&productsWithRank[i].Product),
			Rank:            productsWithRank[i].Rank,
		}
	}
	totalPages := int(math.Ceil(float64(total) / float64(req.Limit)))
	paginationData := &utils.PeginationMeta{
		Total:      total,
		TotalPages: totalPages,
		Limit:      req.Limit,
		Page:       req.Page,
	}
	return results, paginationData, nil
}
