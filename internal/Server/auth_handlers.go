package Server

import (
	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

// @Summary Register a new user
// @Description Create a new user account with email and password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Register request body"
// @Success 201 {object} utils.Response{data=dto.AuthResponse} "Created Success"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Router /auth/register [post]
func (s *Server) register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	response, err := s.authService.Register(&req)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	utils.CreatedResponse(c, response, "Created Success")
}

// @Summary Login user
// @Description Authenticate user with email and password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} utils.Response{data=dto.AuthResponse} "Login Success"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Router /auth/login [post]
func (s *Server) login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	response, err := s.authService.Login(&req)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	utils.SuccessResponse(c, response, "Login Success")
}

// @Summary Refresh access token
// @Description Get a new access token using refresh token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} utils.Response{data=dto.AuthResponse} "Refresh Token Success"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Invalid or expired refresh token"
// @Router /auth/refresh [post]
func (s *Server) refreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	response, err := s.authService.RefreshToken(&req)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	utils.SuccessResponse(c, response, "Refresh Token Success")
}

// @Summary Logout user
// @Description Invalidate refresh token to logout user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token to revoke"
// @Success 200 {object} utils.Response "Successfully Logged Out"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Router /auth/logout [post]
func (s *Server) logout(c *gin.Context) {
	var refreshToken dto.RefreshTokenRequest
	if err := c.ShouldBind(&refreshToken); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	err := s.authService.Logout(refreshToken.RefreshToken)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	utils.SuccessResponse(c, nil, "Successfully Logged Out")
}

// @Summary Get user profile
// @Description Get authenticated user's profile information
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=dto.UserResponse} "User profile"
// @Failure 400 {object} utils.Response "User not found"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Router /users/profile [get]
func (s *Server) GetProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	profile, err := s.userServices.GetProfile(userID)
	if err != nil {
		utils.BadRequestResponse(c, err, "user not found")
		return
	}
	utils.SuccessResponse(c, profile, "Successfully Get Profile")
}

// @Summary Update user profile
// @Description Update authenticated user's profile information
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateProfileRequest true "Profile update data"
// @Success 200 {object} utils.Response{data=dto.UserResponse} "Profile updated"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Router /users/profile [put]
func (s *Server) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req dto.UpdateProfileRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	profile, err := s.userServices.UpdateProfile(userID, &req)
	if err != nil {
		utils.BadRequestResponse(c, err, "error updating profile")
		return
	}
	utils.SuccessResponse(c, profile, "Successfully Update Profile")
}
