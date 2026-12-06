// Package main basically do the main things
package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/internal/config"
	"github.com/mohamadmahdizr/RestAPIProject/internal/database"
	"github.com/mohamadmahdizr/RestAPIProject/internal/logger"
)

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
	fmt.Printf("Server is running on port %s\n", cfg.Server.Port)
}
