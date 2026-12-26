package Server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/mohamadmahdizr/RestAPIProject/docs"
	"github.com/mohamadmahdizr/RestAPIProject/internal/config"
	"github.com/mohamadmahdizr/RestAPIProject/internal/services"
	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

type Server struct {
	config         *config.Config
	db             *gorm.DB
	logger         *zerolog.Logger
	authService    services.AuthServiceInterface
	productService services.ProductServicesInterface
	userServices   services.UserServiceInterface
	uploadService  services.UploadServiceInterface
	cartService    services.CartServiceInterface
	orderService   services.OrderServiceInterface
}

func New(cfg *config.Config,
	db *gorm.DB,
	logger *zerolog.Logger,
	authServiceInp services.AuthServiceInterface,
	productServiceInp services.ProductServicesInterface,
	userServiceInp services.UserServiceInterface,
	uploadServiceInp services.UploadServiceInterface,
	cartServiceInp services.CartServiceInterface,
	orderServiceInp services.OrderServiceInterface) *Server {
	return &Server{
		config:         cfg,
		db:             db,
		logger:         logger,
		authService:    authServiceInp,
		productService: productServiceInp,
		userServices:   userServiceInp,
		uploadService:  uploadServiceInp,
		cartService:    cartServiceInp,
		orderService:   orderServiceInp,
	}
}

func (s *Server) SetupRoutes() *gin.Engine {
	router := gin.New()

	// Using middle wares
	router.Use(gin.Recovery())
	router.Use(gin.Logger())
	router.Use(s.corsMiddleware())
	// Routes
	router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.StaticFile("/api-docs", "./docs/rapidoc.html")

	router.GET("/playground/", s.GraphQLPlaygroundHandler())
	router.GET("/playground/public", s.GraphQLPublicPlaygroundHandler())
	router.GET("/playground/protected", s.GraphQLProtectedPlaygroundHandler())
	graphQlProtected := router.Group("/graphql/protected")
	graphQlProtected.Use(s.authMiddleware())
	graphQlProtected.Use(s.GraphqlMiddleware())
	graphQlProtected.POST("/", s.GraphQLHandler())

	graphQlPublic := router.Group("/graphql/public")
	graphQlPublic.Use(s.GraphqlMiddleware())
	graphQlPublic.POST("/", s.GraphQLHandler())

	router.GET("/health", s.healthCheck)

	router.Static("/uploads", "./uploads")

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{ //nolint:gocritic  //readibility
			auth.POST("/register", s.register)
			auth.POST("/login", s.login)
			auth.POST("/refresh", s.refreshToken)
			auth.POST("/logout", s.logout)
		}
		protected := api.Group("/")
		protected.Use(s.authMiddleware())
		{
			users := protected.Group("/users")
			{ //nolint:gocritic  //readibility
				users.GET("/profile", s.GetProfile)
				users.PUT("/profile", s.UpdateProfile)
			}

			categories := protected.Group("/categories")
			{ //nolint:gocritic  //readibility
				categories.POST("/", s.adminMiddleware(), s.createCategory)
				categories.PUT("/:id", s.adminMiddleware(), s.updateCategory)
				categories.DELETE("/:id", s.adminMiddleware(), s.deleteCategory)
			}
			products := protected.Group("/products")
			{ //nolint:gocritic  //readibility
				products.POST("/", s.adminMiddleware(), s.createProduct)
				products.PUT("/id", s.adminMiddleware(), s.updateProduct)
				products.DELETE("/:id", s.adminMiddleware(), s.deleteProduct)
				products.POST("/:id/image", s.adminMiddleware(), s.uploadProductImage)
			}

			cart := protected.Group("/cart")
			{ //nolint:gocritic  //readibility
				cart.GET("/", s.getCartItems)
				cart.POST("/additems", s.addToCart)
				cart.PUT("/items/:id", s.updateCart)
				cart.DELETE("/items/:id", s.deleteFromCart)
			}

			order := protected.Group("/order")
			{ //nolint:gocritic  //readibility
				order.GET("/", s.GetOrders)
				order.GET("/:id", s.GetOrder)
				order.POST("/", s.CreateOrder)
			}
		}
		api.GET("/categories", s.getCategories)
		api.GET("/products/:id", s.getProduct)
		api.GET("/products", s.getProducts)
		api.GET("/search", s.searchProducts)
	}

	return router
}

func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
