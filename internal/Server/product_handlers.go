package Server

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/services"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

func (s *Server) createCategory(c *gin.Context) {
	var category dto.CreateCategoryRequest
	if err := c.ShouldBind(&category); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category")
		return
	}
	productService := services.NewProductServices(s.db, s.logger)
	response, err := productService.CreateCategory(&category)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "CreateCategory failed")
	}
	utils.CreatedResponse(c, response, "CreateCategory success")
}

func (s *Server) getCategories(c *gin.Context) {
	productService := services.NewProductServices(s.db, s.logger)
	response, err := productService.GetCategory()
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "GetCategory failed")
		return
	}
	utils.SuccessResponse(c, response, "GetCategory success")
}

func (s *Server) updateCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category ID")
		return
	}
	var category dto.UpdateCategoryRequest
	if err := c.ShouldBind(&category); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category")
		return
	}
	productService := services.NewProductServices(s.db, s.logger)
	response, err := productService.UpdateCategory(uint(id), &category)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "UpdateCategory failed")
		return
	}
	utils.SuccessResponse(c, response, "UpdateCategory success")
}

func (s *Server) deleteCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category ID")
		return
	}
	productService := services.NewProductServices(s.db, s.logger)
	if err := productService.DeleteCategory(uint(id)); err != nil {
		utils.InternalServerErrorResponse(c, err, "DeleteCategory failed")
		return
	}
	utils.SuccessResponse(c, nil, "DeleteCategory success")
}

func (s *Server) createProduct(c *gin.Context) {
	var product dto.CreateProductRequest
	if err := c.ShouldBind(&product); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category")
		return
	}
	productService := services.NewProductServices(s.db, s.logger)
	response, err := productService.CreateProduct(&product)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "CreateProduct failed")
		return
	}
	utils.CreatedResponse(c, response, "CreateProduct success")
}

func (s *Server) getProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "1"))
	productService := services.NewProductServices(s.db, s.logger)
	response, peginationMeta, err := productService.GetProducts(page, limit)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "GetProducts failed")
		return
	}
	utils.PeginatedSuccessResponse(c, response, "Success", *peginationMeta)
}

func (s *Server) updateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category ID")
		return
	}
	var product dto.UpdateProductRequest
	if err := c.ShouldBind(&product); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category")
		return
	}
	productService := services.NewProductServices(s.db, s.logger)
	response, err := productService.UpdateProduct(uint(id), &product)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "UpdateProduct failed")
		return
	}
	utils.SuccessResponse(c, response, "UpdateProduct success")
}

func (s *Server) deleteProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category ID")
		return
	}
	productService := services.NewProductServices(s.db, s.logger)
	if err := productService.DeleteProduct(uint(id)); err != nil {
		utils.InternalServerErrorResponse(c, err, "DeleteProduct failed")
		return
	}
	utils.SuccessResponse(c, nil, "DeleteProduct success")
}

func (s *Server) getProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category ID")
		return
	}
	productService := services.NewProductServices(s.db, s.logger)
	response, err := productService.GetProduct(uint(id))
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "GetProduct failed")
		return
	}
	utils.SuccessResponse(c, response, "GetProduct success")
}
