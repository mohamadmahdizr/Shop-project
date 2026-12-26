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
	if _, err := as.userRepo.GetByEmail(req.Email); err == nil {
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
	if err := as.userRepo.Create(&user); err != nil {
		return nil, err
	}

	cart := models.Cart{UserID: user.ID}
	if err := as.cartRepo.Create(&cart); err != nil {
		fmt.Printf("Error creating cart: %v\n", err)
	}
	return as.generateAuthResponse(&user)
}

func (as *AuthService) Login(request *dto.LoginRequest) (*dto.AuthResponse, error) {
	var user models.User
	if _, err := as.userRepo.GetByEmailAndActive(request.Email, true); err != nil {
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
	RefreshToken, err := as.userRepo.GetValidRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("refresh token not found or expired")
	}

	user, err := as.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	_ = as.userRepo.DeleteRefreshTokenByID(RefreshToken.UserID)
	return as.generateAuthResponse(user)
}

func (as *AuthService) Logout(refreshToken string) error {
	return as.userRepo.DeleteRefreshToken(refreshToken)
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
	_ = as.userRepo.CreateRefreshToken(&refreshTokenModel)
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
