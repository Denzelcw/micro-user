package main

import (
	_ "account/docs"
	"account/internal/config"
	"account/internal/logger"
	"account/internal/repository"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// @title Account Service
// @version 1.0
// @description Account Service
// @host localhost:8080
// BasePath /
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	l := logger.New(cfg)

	db, err := gorm.Open(postgres.Open(cfg.DBDsn), &gorm.Config{})
	if err != nil {
		l.Error().Msgf("Failed to connect to database: %v", err)
		return
	}
	l.Info().Msgf("Connected to database")

	repo := repository.NewRepository(db, &l)
	_ = repo

	router := gin.Default()
	err = router.SetTrustedProxies([]string{"127.0.0.1"})
	if err != nil {
		l.Error().Msgf("Error setting trusted proxies: %v", err)
		return
	}
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/ping", PingExampe)
	router.Run(fmt.Sprintf(":%d", cfg.Port))

	l.Info().Msg("Starting server")
}

// PingExample godoc
// @Summary		Проверка доступности сервера
// @Description Возвращает pong
// @Tags        health
// @Success     200 {string} string "pong"
// @Router      /ping [get]
func PingExampe(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}
