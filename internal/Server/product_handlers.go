package Server

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/providers"
	"github.com/mohamadmahdizr/RestAPIProject/internal/services"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

func (s *Server) createCategory(c *gin.Context) {
	var category dto.CreateCategoryRequest
	if err := c.ShouldBind(&category); err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category")
		return
	}
	response, err := s.productService.CreateCategory(&category)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "CreateCategory failed")
	}
	utils.CreatedResponse(c, response, "CreateCategory success")
}

func (s *Server) getCategories(c *gin.Context) {
	response, err := s.productService.GetCategory()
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
	response, err := s.productService.UpdateCategory(uint(id), &category)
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
	if err := s.productService.DeleteCategory(uint(id)); err != nil {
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

	response, err := s.productService.CreateProduct(&product)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "CreateProduct failed")
		return
	}
	utils.CreatedResponse(c, response, "CreateProduct success")
}

func (s *Server) getProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "1"))

	response, peginationMeta, err := s.productService.GetProducts(page, limit)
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

	response, err := s.productService.UpdateProduct(uint(id), &product)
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

	if err := s.productService.DeleteProduct(uint(id)); err != nil {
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

	response, err := s.productService.GetProduct(uint(id))
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "GetProduct failed")
		return
	}
	utils.SuccessResponse(c, response, "GetProduct success")
}

func (s *Server) uploadProductImage(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid Category ID")
		return
	}
	file, err := c.FormFile("image")
	if err != nil {
		utils.BadRequestResponse(c, err, "Invalid image file")
		return
	}
	uploadProvider := providers.NewLocalUploadProvider(s.config.Upload.Path)
	uploadServices := services.NewUploadService(uploadProvider)

	url, err := uploadServices.UploadProductImage(file, uint(id))
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "UploadProductImage failed")
		return
	}
	if err := s.productService.AddProductImages(uint(id), url, file.Filename); err != nil {
		utils.InternalServerErrorResponse(c, err, "AddProductImages failed")
		return
	}
	utils.SuccessResponse(c, map[string]string{"url": url}, "AddProductImages success")
}
