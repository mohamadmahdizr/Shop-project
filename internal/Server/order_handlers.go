package Server

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

func (s *Server) CreateOrder(c *gin.Context) {
	userID := c.GetUint("user_id")

	response, err := s.orderService.CreateOrder(userID)
	if err != nil {
		utils.BadRequestResponse(c, err, "Unable to create order")
		return
	}
	utils.CreatedResponse(c, response, "Created order")
}

func (s *Server) GetOrders(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "1"))

	response, meta, err := s.orderService.GetOrders(userID, page, limit)
	if err != nil {
		utils.BadRequestResponse(c, err, "Unable to get orders")
		return
	}
	utils.PeginatedSuccessResponse(c, response, "Get Successfully", *meta)
}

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
