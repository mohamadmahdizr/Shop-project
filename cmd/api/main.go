// Package main basically do the main things
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/Events"
	"github.com/mohamadmahdizr/RestAPIProject/internal/Server"
	"github.com/mohamadmahdizr/RestAPIProject/internal/config"
	"github.com/mohamadmahdizr/RestAPIProject/internal/database"
	"github.com/mohamadmahdizr/RestAPIProject/internal/interfaces"
	"github.com/mohamadmahdizr/RestAPIProject/internal/logger"
	"github.com/mohamadmahdizr/RestAPIProject/internal/providers"
	"github.com/mohamadmahdizr/RestAPIProject/internal/repositories"
	"github.com/mohamadmahdizr/RestAPIProject/internal/services"
)

// @title Shop API
// @version 1.0
// @description Good deployable RESTAPI project
// @termOfService  http://swagger.io/terms

// @contact.name   Mohamad mahdi Zarei
// @contact.url    https://t.me/Mohamad_Zarei
// @contact.email  zarym0142@gmail.com

// @license.name   Apache 2.0
// @license.url    http://www.apache.org/license/LICENSE-2.0.html

// @host  localhost:8080
// @BasePath /api/v1
// schemas  http https

// @securityDefinitions.apikey  BearerAuth
// @in header
// @name Authorization
// @description  Type  "Bearer" followed by a space and JWT Token.

func main() {
	log := logger.New()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}
	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	mainDB, err := db.DB()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer func() {
		if err := mainDB.Close(); err != nil {
			log.Error().Err(err).Msg("failed to close main database")
		}
	}()
	gin.SetMode(cfg.Server.GinMode)
	ctx := context.Background()
	eventPubliser, _ := Events.NewEventPublisher(ctx, &cfg.AWS)

	userRepo := repositories.NewUserRepository(db)
	cartRepo := repositories.NewCartRepository(db)
	productRepo := repositories.NewProductRepository(db)
	orderRepo := repositories.NewOrderRepository()
	authService := services.NewAuthService(cfg, *eventPubliser, userRepo, cartRepo)
	productService := services.NewProductServices(productRepo, &log)
	userServices := services.NewUserService(db)
	cartService := services.NewCartService(db)
	orderService := services.NewOrderService(db, orderRepo, cartRepo, productRepo)
	var uploadProvider interfaces.UploadProvider
	if cfg.Upload.Provider == "s3" {
		uploadProvider = providers.NewS3Provider(cfg)
	} else {
		uploadProvider = providers.NewLocalUploadProvider(cfg.Upload.Path)
	}

	uploadService := services.NewUploadService(uploadProvider)
	srv := Server.New(cfg, db, &log,
		authService, productService,
		userServices, uploadService,
		cartService,
		orderService)
	router := srv.SetupRoutes()
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	go func() {
		log.Info().Msg("starting http server")
		if err := httpServer.ListenAndServe(); err != nil && errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("failed to start http server")
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("failed to shutdown http server")
		return
	}
	log.Info().Msg("shutdown http server")
	log.Info().Msg("server started")
}
