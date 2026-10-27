package app

import (
	"account/internal/config"
	"account/internal/repository"
	"account/internal/server"
	"account/internal/service"
	"context"
	account "contracts/account/go"
	"database/sql"
	"fmt"
	"net"

	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const migrationDir = "internal/migrations"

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

func (a *App) Run(ctx context.Context) error {
	accountServer, err := a.getAccountServer(ctx)
	if err != nil {
		return fmt.Errorf("failed to get server: %w", err)
	}

	a.grpcServer = getGrpcServer(accountServer)

	listenAddr := fmt.Sprintf("%s:%d", a.cfg.Host, a.cfg.Port)
	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		a.log.Fatal().Err(err).Msgf("Failed to listen on %s: %v", listenAddr, err)
		return err
	}

	a.log.Info().Msgf("gRPC server listening on %s", listenAddr)

	serverErrCh := make(chan error, 1)

	go func() {
		serverErrCh <- a.grpcServer.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		a.grpcServer.GracefulStop()
		return ctx.Err()
	case err := <-serverErrCh:
		if err != nil {
			a.log.Error().Err(err).Msg("failed to serve")
		}
		return err
	}
}

func (a *App) runMigrations(ctx context.Context) error {
	dialect := string(goose.DialectPostgres)
	if err := goose.SetDialect(dialect); err != nil {
		return fmt.Errorf("failed to set migration dialect: %w", err)
	}

	dbGoose, err := sql.Open(dialect, a.cfg.DBDsn)
	if err != nil {
		return fmt.Errorf("failed to create sql connection: %w", err)
	}
	defer dbGoose.Close()

	if err := goose.UpContext(ctx, dbGoose, migrationDir); err != nil {
		return fmt.Errorf("failed to up mirations: %w", err)
	}

	return nil
}

func (a *App) getAccountRepo(ctx context.Context) (*repository.Repository, error) {
	if a.accountRepo == nil {
		if err := a.runMigrations(ctx); err != nil {
			return nil, fmt.Errorf("failed to get repository: %w", err)
		}

		db, err := gorm.Open(postgres.Open(a.cfg.DBDsn), &gorm.Config{})
		if err != nil {
			return nil, fmt.Errorf("gorm init failed: %w", err)
		}
		a.accountRepo = repository.NewRepository(db, a.log)
	}

	return a.accountRepo, nil
}

func (a *App) getAccountService(ctx context.Context) (*service.AccountService, error) {
	if a.accountService == nil {
		repo, err := a.getAccountRepo(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get repository: %w", err)
		}
		a.accountService = service.New(repo, a.log)
	}

	return a.accountService, nil
}

func (a *App) getAccountServer(ctx context.Context) (*server.Server, error) {
	if a.accountSrv == nil {
		svc, err := a.getAccountService(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get account service: %w", err)
		}
		a.accountSrv = server.New(svc, a.log)
	}

	return a.accountSrv, nil
}

func (a *App) Close(ctx context.Context) error {
	if a.grpcServer != nil {
		a.grpcServer.GracefulStop()
	}
	return nil
}

func getGrpcServer(srv *server.Server) *grpc.Server {
	grpcSrv := grpc.NewServer()
	account.RegisterAccountServer(grpcSrv, srv)
	return grpcSrv
}
