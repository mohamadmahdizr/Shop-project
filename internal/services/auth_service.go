package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/mohamadmahdizr/RestAPIProject/internal/Events"
	"github.com/mohamadmahdizr/RestAPIProject/internal/config"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"github.com/mohamadmahdizr/RestAPIProject/internal/repositories"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

type AuthService struct {
	userRepo       repositories.UserRepositoryInterface
	cartRepo       repositories.CartRepositoryInterface
	config         *config.Config
	eventPublisher Events.EventPublisher
}

// nolint directives: issues
var _AuthServiceInterface = (*AuthService)(nil)

func NewAuthService(cfg *config.Config,
	event Events.EventPublisher,
	userRepo repositories.UserRepositoryInterface,
	cartRepo repositories.CartRepositoryInterface) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		cartRepo:       cartRepo,
		config:         cfg,
		eventPublisher: event,
	}
}

func (as *AuthService) Register(req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	var existingUser models.User
	if err := as.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, errors.New("user already exists")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := models.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  hashedPassword,
		Phone:     req.Phone,
		Role:      models.UserRoleCustomer,
	}
	if err := as.db.Omit("is_active").Create(&user).Error; err != nil {
		return nil, err
	}

	cart := models.Cart{UserID: user.ID}
	if err := as.db.Create(&cart).Error; err != nil {
		fmt.Printf("Error creating cart: %v\n", err)
	}
	if err != nil {
		return nil, err
	}
	return as.generateAuthResponse(&user)
}

func (as *AuthService) Login(request *dto.LoginRequest) (*dto.AuthResponse, error) {
	var user models.User
	if err := as.db.Where("email = ? AND is_active = ?", request.Email, true).First(&user).Error; err != nil {
		return nil, err
	}
	if !utils.VerifyPassword(request.Password, user.Password) {
		return nil, errors.New("invalid password")
	}
	_ = as.eventPublisher.Publish("user_logged_in", user, make(map[string]string))
	return as.generateAuthResponse(&user)
}

func (as *AuthService) RefreshToken(req *dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
	claims, err := utils.ValidateToken(req.RefreshToken, as.config.JWT.Secret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	var RefreshToken models.RefreshToken
	if err := as.db.Where("token = ? AND expires_at > ?", req.RefreshToken, claims.ExpiresAt).First(&RefreshToken).Error; err != nil {
		return nil, errors.New("refresh token not found or expired")
	}
	var user models.User
	if err := as.db.Where("email = ?", claims.Email).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}
	as.db.Delete(&RefreshToken)
	return as.generateAuthResponse(&user)
}

func (as *AuthService) Logout(refreshToken string) error {
	return as.db.Where("token = ?", refreshToken).Delete(&models.RefreshToken{}).Error
}

func (as *AuthService) generateAuthResponse(user *models.User) (*dto.AuthResponse, error) {
	accessToken, refreshToken, err := utils.GenerateTokenPair(&as.config.JWT, user.ID,
		user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	refreshTokenModel := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(as.config.JWT.RefreshTokenExpires),
	}
	as.db.Create(&refreshTokenModel)
	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: dto.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Phone:     user.Phone,
			Role:      string(user.Role),
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	}, nil
}
