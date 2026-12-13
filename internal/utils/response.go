package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Error   string      `json:"error"`
}

type PeginatedResponse struct {
	Response
	Meta PeginationMeta `json:"meta"`
}
type PeginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func SuccessResponse(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
		Message: message,
	})
}

func CreatedResponse(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Data:    data,
		Message: message,
	})
}

func ErrorResponse(c *gin.Context, err error, message string, statusCode int) {
	response := Response{
		Success: false,
		Message: message,
	}
	if err != nil {
		response.Error = err.Error()
	}
	c.JSON(statusCode, response)
}

func BadRequestResponse(c *gin.Context, err error, message string) {
	ErrorResponse(c, err, message, http.StatusBadRequest)
}

func UnauthorizedResponse(c *gin.Context, message string) {
	ErrorResponse(c, nil, message, http.StatusUnauthorized)
}

func ForbiddenResponse(c *gin.Context, message string) {
	ErrorResponse(c, nil, message, http.StatusForbidden)
}

func NotFoundResponse(c *gin.Context, err error, message string) {
	ErrorResponse(c, err, message, http.StatusNotFound)
}

func InternalServerErrorResponse(c *gin.Context, err error, message string) {
	ErrorResponse(c, err, message, http.StatusInternalServerError)
}

func PeginatedSuccessResponse(c *gin.Context, data interface{}, message string, meta PeginationMeta) {
	c.JSON(http.StatusOK, PeginatedResponse{
		Response: Response{
			Success: true,
			Data:    data,
			Message: message,
		},
		Meta: meta,
	})
}
