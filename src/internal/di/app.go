package di

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"tictactoe/config"
	gameRepo "tictactoe/internal/datasource/postgres/game"
	userRepo "tictactoe/internal/datasource/postgres/user"
	gameService "tictactoe/internal/domain/service/game"
	userService "tictactoe/internal/domain/service/user"
	gameHttp "tictactoe/internal/web/http/game"
	userHttp "tictactoe/internal/web/http/user"
	"tictactoe/logger"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		newLogger,
		newPgxPool,
		databaseConnectTimeout,
		gameRepo.NewGameRepository,
		asGameRepository,
		gameService.NewGameService,
		asGameService,
		gameHttp.NewGameHTTPHandler,
		userRepo.NewUserRepository,
		asUserRepository,
		userService.NewUserService,
		asAuthUserService,
		userService.NewAuthService,
		asUserHTTPService,
		userHttp.NewUserAuthenticator,
		userHttp.NewUserHTTPHandler,
		newMux,
		newHTTPServer,
	),
	fx.Invoke(
		registerHTTPServer,
		registerPgxPool,
	),
)

func newLogger(cfg config.Config) *slog.Logger {
	log := logger.SetupLogger(cfg.Env)
	return log
}

func newPgxPool(cfg config.Config) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse poolConfig: %w", err)
	}

	poolConfig.ConnConfig.ConnectTimeout = cfg.Database.ConnectTimeout

	return pgxpool.NewWithConfig(context.Background(), poolConfig)
}

func databaseConnectTimeout(cfg config.Config) time.Duration {
	return cfg.Database.OperationTimeout
}

func asGameRepository(r *gameRepo.GameRepository) gameService.GameRepository {
	return r
}

func asGameService(s *gameService.GameService) gameHttp.GameService {
	return s
}

func asUserRepository(r *userRepo.UserRepository) userService.UserRepository {
	return r
}

func asAuthUserService(s *userService.UserService) userService.UserService {
	return *s
}

func asUserHTTPService(s *userService.AuthService) userHttp.UserService {
	return s
}

func newMux(games *gameHttp.GameHTTPHandler, users *userHttp.UserHTTPHandler) *http.ServeMux {
	mux := http.NewServeMux()
	games.RegisterRoutes(mux)
	users.RegisterRoutes(mux)
	return mux
}

func newHTTPServer(cfg config.Config, mux *http.ServeMux) *http.Server {
	return &http.Server{
		Addr:         net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port)),
		Handler:      mux,
		ReadTimeout:  cfg.Server.Timeout,
		WriteTimeout: cfg.Server.Timeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
}

func registerHTTPServer(lc fx.Lifecycle, server *http.Server, log *slog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("server listening", "addr", server.Addr)
			go func() {
				if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Error("http server stopped", "err", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("http shutting down")
			err := server.Shutdown(ctx)
			if err != nil {
				log.Error("http shutdown failed", "err", err)
			}
			return err
		},
	})
}

func registerPgxPool(lc fx.Lifecycle, pool *pgxpool.Pool) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			pool.Close()
			return nil
		},
	})
}
