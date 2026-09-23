package app

import (
	"auth/internal/config"
	"auth/internal/repository"
	"auth/internal/server"
	"auth/internal/service"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
)

type App struct {
	cfg *config.Config
	log *zerolog.Logger

	accountRepo    *repository.Repository
	accountService *service.AccountService
	accountSrv     *server.Server
	grpcServer     *grpc.Server
}

func New(cfg *config.Config, log *zerolog.Logger) *App {
	return &App{
		cfg: cfg,
		log: log,
	}
}
