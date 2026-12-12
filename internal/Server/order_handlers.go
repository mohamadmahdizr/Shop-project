package Server

import (
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

// @Summary Create a new order
// @Description Create an order from the user's cart
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 201 {object} utils.Response{data=dto.OrderResponse} "Order created"
// @Failure 400 {object} utils.Response "Unable to create order"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /order [post]
func (s *Server) CreateOrder(c *gin.Context) {
	userID := c.GetUint("user_id")

	response, err := s.orderService.CreateOrder(userID)
	if err != nil {
		utils.BadRequestResponse(c, err, "Unable to create order")
		return
	}
	utils.CreatedResponse(c, response, "Created order")
}

// @Summary Get all orders
// @Description Get paginated list of user's orders
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} utils.PeginatedResponse{data=[]dto.OrderResponse} "Orders retrieved"
// @Failure 400 {object} utils.Response "Unable to get orders"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /order [get]
func (s *Server) GetOrders(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	response, meta, err := s.orderService.GetOrders(userID, page, limit)
	if err != nil {
		utils.BadRequestResponse(c, err, "Unable to get orders")
		return
	}
	utils.PeginatedSuccessResponse(c, response, "Get Successfully", *meta)
}

// @Summary Get order by ID
// @Description Get a specific order by its ID
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Order ID"
// @Success 200 {object} utils.Response{data=dto.OrderResponse} "Order retrieved"
// @Failure 400 {object} utils.Response "Invalid Order ID"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 404 {object} utils.Response "Order not found"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /order/{id} [get]
func (s *Server) GetOrder(c *gin.Context) {
	userID := c.GetUint("user_id")
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Order ID is not a number")
		return
	}
	response, err := s.orderService.GetOrder(userID, uint(orderID))
	if err != nil {
		utils.BadRequestResponse(c, err, "Unable to get order")
		return
	}
	utils.SuccessResponse(c, response, "Got Order Successfully")
}
