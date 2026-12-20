package services

import (
	"errors"

	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

// nolint directives: issues
var _UserServiceInterface = (*UserService)(nil)

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db}
}

func (u *UserService) GetProfile(userID uint) (*dto.UserResponse, error) {
	var user models.User
	if err := u.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Phone:     user.Phone,
		Role:      string(user.Role),
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (u *UserService) UpdateProfile(userID uint, req *dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	var user models.User
	if err := u.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}
	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.Phone = req.Phone

	if err := u.db.Save(&user).Error; err != nil {
		return nil, errors.New("could not update user")
	}

	return u.GetProfile(userID)
}
