package Server

import (
	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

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
	utils.SuccessResponse(c, nil, "SuccessFully Logged Out")
}

func (s *Server) GetProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	profile, err := s.userServices.GetProfile(userID)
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
	profile, err := s.userServices.UpdateProfile(userID, &req)
	if err != nil {
		utils.BadRequestResponse(c, err, "error updating profile")
		return
	}
	utils.SuccessResponse(c, profile, "Successfully Update Profile")
}
