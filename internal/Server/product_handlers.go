package Server

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/dto"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
)

// @Summary Create a new category
// @Description Create a new product category (Admin only)
// @Tags Categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateCategoryRequest true "Category data"
// @Success 201 {object} utils.Response{data=dto.CategoryResponse} "Category created"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 403 {object} utils.Response "Forbidden - Admin required"
// @Router /categories [post]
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

// @Summary Get all categories
// @Description Retrieve list of all product categories
// @Tags Categories
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=[]dto.CategoryResponse} "Categories retrieved"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /categories [get]
func (s *Server) getCategories(c *gin.Context) {
	response, err := s.productService.GetCategory()
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "GetCategory failed")
		return
	}
	utils.SuccessResponse(c, response, "GetCategory success")
}

// @Summary Update a category
// @Description Update an existing product category (Admin only)
// @Tags Categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Category ID"
// @Param request body dto.UpdateCategoryRequest true "Category update data"
// @Success 200 {object} utils.Response{data=dto.CategoryResponse} "Category updated"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 403 {object} utils.Response "Forbidden - Admin required"
// @Failure 404 {object} utils.Response "Category not found"
// @Router /categories/{id} [put]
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

// @Summary Delete a category
// @Description Delete a product category (Admin only)
// @Tags Categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Category ID"
// @Success 200 {object} utils.Response "Category deleted"
// @Failure 400 {object} utils.Response "Invalid Category ID"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 403 {object} utils.Response "Forbidden - Admin required"
// @Failure 404 {object} utils.Response "Category not found"
// @Router /categories/{id} [delete]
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

// @Summary Create a new product
// @Description Create a new product (Admin only)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateProductRequest true "Product data"
// @Success 201 {object} utils.Response{data=dto.ProductResponse} "Product created"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 403 {object} utils.Response "Forbidden - Admin required"
// @Router /products [post]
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

// @Summary Get all products
// @Description Retrieve paginated list of products with optional filtering
// @Tags Products
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} utils.PeginatedResponse{data=[]dto.ProductResponse} "Products retrieved"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /products [get]
func (s *Server) getProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	response, peginationMeta, err := s.productService.GetProducts(page, limit)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "GetProducts failed")
		return
	}
	utils.PeginatedSuccessResponse(c, response, "Success", *peginationMeta)
}

// @Summary Update a product
// @Description Update an existing product (Admin only)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param request body dto.UpdateProductRequest true "Product update data"
// @Success 200 {object} utils.Response{data=dto.ProductResponse} "Product updated"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 403 {object} utils.Response "Forbidden - Admin required"
// @Failure 404 {object} utils.Response "Product not found"
// @Router /products/{id} [put]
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

// @Summary Delete a product
// @Description Delete a product (Admin only)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} utils.Response "Product deleted"
// @Failure 400 {object} utils.Response "Invalid Product ID"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 403 {object} utils.Response "Forbidden - Admin required"
// @Failure 404 {object} utils.Response "Product not found"
// @Router /products/{id} [delete]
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

// @Summary Get a product by ID
// @Description Retrieve a single product by its ID
// @Tags Products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} utils.Response{data=dto.ProductResponse} "Product retrieved"
// @Failure 400 {object} utils.Response "Invalid Product ID"
// @Failure 404 {object} utils.Response "Product not found"
// @Failure 500 {object} utils.Response "Internal Server Error"
// @Router /products/{id} [get]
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

// @Summary Upload product image
// @Description Upload an image for a product (Admin only)
// @Tags Products
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param image formData file true "Product image file"
// @Success 200 {object} utils.Response{data=map[string]string} "Image uploaded"
// @Failure 400 {object} utils.Response "Invalid Request"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 403 {object} utils.Response "Forbidden - Admin required"
// @Failure 500 {object} utils.Response "Upload failed"
// @Router /products/{id}/image [post]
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

	url, err := s.uploadService.UploadProductImage(file, uint(id))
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

func (s *Server) searchProducts(c *gin.Context) {
	var request dto.SearchProductsRequest
	if err := c.ShouldBind(&request); err != nil {
		utils.BadRequestResponse(c, err, "Invalid request")
		return
	}
	result, meta, err := s.productService.SearchProduct(&request)
	if err != nil {
		utils.InternalServerErrorResponse(c, err, "SearchProducts failed")
		return
	}

	utils.PeginatedSuccessResponse(c, result, "SearchProducts success", *meta)
}
