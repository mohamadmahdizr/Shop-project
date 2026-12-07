package services

import (
	"errors"

	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

type ProductServices struct {
	db *gorm.DB
}

func NewProductServices(db *gorm.DB) *ProductServices {
	return &ProductServices{
		db: db,
	}
}

func (p *ProductServices) CreateCategory(req *dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	category := models.Category{
		Name:        req.Name,
		Description: req.Description,
	}
	if err := p.db.Create(&category).Error; err != nil {
		return nil, errors.New("error creating Category")
	}
	return &dto.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		IsActive:    category.IsActive,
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
	}, nil
}

func (p *ProductServices) DeleteCategory(id uint) error {
	return p.db.Delete(&models.Category{}, id).Error
}
