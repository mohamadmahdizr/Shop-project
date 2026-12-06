package dto

type RegisterRequest struct {
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,password,min=8,max=24"`
	FirstName string `json:"first_name" binding:"required,max=30"`
	LastName  string `json:"last_name" binding:"required,max=30"`
	Phone     string `json:"phone" binding:"max=20"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,password,min=8,max=24"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required,refresh_token"`
}

type AuthResponse struct {
	AccessToken  string       `json:"access_token"`
	User         UserResponse `json:"user"`
	RefreshToken string       `json:"refresh_token"`
}
type UserResponse struct {
	ID        uint   `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
}

type UpdateProfileRequest struct {
	FirstName string `json:"first_name" binding:"required,max=30"`
	LastName  string `json:"last_name" binding:"required,max=30"`
	Phone     string `json:"phone"`
}
