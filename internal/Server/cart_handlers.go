package Server

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

func (s *Server) AddToCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req dto.AddToCartRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Params")
		return
	}
	response, err := s.cartService.AddToCart(userID, &req)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "Failed to add to cart")
		return
	}
	utils.CreatedResponse(c, response, "Item Added Successfully")
}

func (s *Server) DeleteFromCart(c *gin.Context) {
	itemID, err := strconv.ParseUint(c.Param("item_id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Item ID")
		return
	}
	userID := c.GetUint("user_id")
	err = s.cartService.DeleteCartItem(userID, uint(itemID))
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "Failed to delete item")
		return
	}
}

func (s *Server) UpdateCart(c *gin.Context) {
	itemID, err := strconv.ParseUint(c.Param("item_id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Item ID")
		return
	}
	var req dto.UpdateCartItemRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Params")
		return
	}
	userID := c.GetUint("user_id")
	response, err := s.cartService.UpdateCartItem(userID, uint(itemID), &req)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "Failed to update item")
		return
	}
	utils.SuccessResponse(c, response, "Item Updated Successfully")
}

func (s *Server) GetCartItems(c *gin.Context) {
	userID := c.GetUint("user_id")
	response, err := s.cartService.GetCart(userID)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "Failed to get cart")
		return
	}
	utils.SuccessResponse(c, response, "Cart Get Successfully")
}
