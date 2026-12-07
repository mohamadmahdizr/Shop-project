package Server

import (
	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/services"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

func (s *Server) register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	authService := services.NewAuthService(s.db, s.config)
	response, err := authService.Register(&req)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	utils.CreatedResponse(c, response, "Created Success")
}

func (s *Server) login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	authService := services.NewAuthService(s.db, s.config)
	response, err := authService.Login(&req)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	utils.SuccessResponse(c, response, "Login Success")
}

func (s *Server) refreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	authService := services.NewAuthService(s.db, s.config)
	response, err := authService.RefreshToken(&req)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	utils.SuccessResponse(c, response, "Refresh Token Success")
}

func (s *Server) logout(c *gin.Context) {
	var refreshToken dto.RefreshTokenRequest
	if err := c.ShouldBind(&refreshToken); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	authService := services.NewAuthService(s.db, s.config)
	err := authService.Logout(refreshToken.RefreshToken)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	utils.SuccessResponse(c, nil, "SuccessFully Logged Out")
}

func (s *Server) GetProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	userService := services.NewUserService(s.db)

	profile, err := userService.GetProfile(userID)
	if err != nil {
		utils.BadRequestResponse(c, err, "user not found")
		return
	}
	utils.SuccessResponse(c, profile, "Successfully Get Profile")
}

func (s *Server) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req dto.UpdateProfileRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Request")
		return
	}
	userService := services.NewUserService(s.db)
	profile, err := userService.UpdateProfile(userID, &req)
	if err != nil {
		utils.BadRequestResponse(c, err, "error updating profile")
		return
	}
	utils.SuccessResponse(c, profile, "Successfully Update Profile")
}
