package Server

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

// @Summary Add item to cart
// @Description Add a product to the user's cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.AddToCartRequest true "Cart item data"
// @Success 201 {object} utils.Response{data=dto.CartResponse} "Item added to cart"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /cart/additems [post]
func (s *Server) addToCart(c *gin.Context) {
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

// @Summary Remove item from cart
// @Description Remove a specific item from the user's cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Cart item ID"
// @Success 200 {object} utils.Response "Item removed from cart"
// @Failure 400 {object} utils.Response "Invalid Item ID"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 404 {object} utils.Response "Item not found"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /cart/items/{id} [delete]
func (s *Server) deleteFromCart(c *gin.Context) {
	itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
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
	utils.SuccessResponse(c, nil, "Item Deleted Successfully")
}

// @Summary Update cart item quantity
// @Description Update the quantity of a specific item in the user's cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Cart item ID"
// @Param request body dto.UpdateCartItemRequest true "Updated quantity"
// @Success 200 {object} utils.Response{data=dto.CartItemResponse} "Item updated"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 404 {object} utils.Response "Item not found"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /cart/items/{id} [put]
func (s *Server) updateCart(c *gin.Context) {
	itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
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

// @Summary Get cart items
// @Description Get all items in the user's cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=dto.CartResponse} "Cart retrieved"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /cart [get]
func (s *Server) getCartItems(c *gin.Context) {
	userID := c.GetUint("user_id")
	response, err := s.cartService.GetCart(userID)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "Failed to get cart")
		return
	}
	utils.SuccessResponse(c, response, "Cart Get Successfully")
}
