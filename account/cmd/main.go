package main

import (
	_ "account/docs"
	"account/internal/config"
	"account/internal/logger"
	_ "account/internal/migrations"
	"account/internal/repository"
	"account/internal/server"
	"account/internal/service"
	accountbp "contracts/account/go"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pressly/goose/v3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "github.com/lib/pq"
)

const migrationDir = "internal/migrations"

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

	migrationConn, err := db.DB()
	if migrationConn == nil {
		l.Fatal().Err(err).Msg("db connection is nil")
	}

	dialect := string(goose.DialectPostgres)
	if err := goose.SetDialect(dialect); err != nil {
		l.Fatal().Err(err).Msgf("Failed to set migration dialect")
	}

	dbGoose, err := sql.Open(dialect, cfg.DBDsn)
	if err != nil {
		l.Fatal().Err(err).Msgf("Failed to create sql connection")
	}

	if err := goose.Up(dbGoose, migrationDir); err != nil {
		l.Fatal().Err(err).Msgf("Failed to up mirations")
	}

	repo := repository.NewRepository(db, &l)
	appService := service.New(repo, &l)
	srv := server.New(appService, &l)

	grpcServer := grpc.NewServer()
	accountbp.RegisterAccountServer(grpcServer, srv)

	listenAddr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		l.Error().Msgf("Failed to listen on %s: %v", listenAddr, err)
		return
	}

	healthSrv := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthSrv)
	reflection.Register(grpcServer)

	l.Info().Msgf("Serving gRPC on %s", listenAddr)
	if err := grpcServer.Serve(lis); err != nil {
		l.Error().Msgf("Failed to serve gRPC: %v", err)
		return
	}

	//router := gin.Default()
	//err = router.SetTrustedProxies([]string{"127.0.0.1"})
	//if err != nil {
	//	l.Error().Msgf("Error setting trusted proxies: %v", err)
	//	return
	//}
	//router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	//router.GET("/ping", PingExampe)
	//router.Run(fmt.Sprintf(":%d", cfg.Port))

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
