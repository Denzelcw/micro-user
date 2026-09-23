package main

import (
	_ "account/docs"
	"account/internal/app"
	"account/internal/config"
	"account/internal/logger"
	_ "account/internal/migrations"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// @title Account Service
// @version 1.0
// @description Account Service
// @host localhost:8080
// BasePath /
func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	l := logger.New(cfg)
	
	application := app.New(cfg, &l)

	if err := application.Run(ctx); err != nil {
		l.Fatal().Err(err).Msg("application failed")
	}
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
