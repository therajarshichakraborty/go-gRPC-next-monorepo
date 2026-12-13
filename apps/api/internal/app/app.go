/*
Package app is the composition root of the API process.

Run validates configuration, connects to PostgreSQL and Redis, applies migrations,
boots the enabled modules, runs their seeders and serves traffic until the context
is cancelled, then shuts everything down gracefully.
*/
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/go-grpc-next-monorepo/apps/api/internal/cache"
	"github.com/go-grpc-next-monorepo/apps/api/internal/config"
	"github.com/go-grpc-next-monorepo/apps/api/internal/database"
	"github.com/go-grpc-next-monorepo/apps/api/internal/modules"
	"github.com/go-grpc-next-monorepo/apps/api/internal/server"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/interceptor"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/logger"
)

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(cfg.App.LogLevel, cfg.App.LogFormat)

	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	if cfg.Database.RunMigrations {
		if err := database.Migrate(ctx, db); err != nil {
			return err
		}
		log.Info("database migrations applied")
	}

	redisClient, err := cache.Connect(ctx, cfg.Redis.URL)
	if err != nil {
		return err
	}
	defer redisClient.Close()
	appCache := cache.New(redisClient, cfg.Redis.CacheTTL)

	deps := modules.Dependencies{Config: cfg, Logger: log, DB: db, Cache: appCache}

	mux := http.NewServeMux()
	router := modules.NewRouter(mux, connect.WithInterceptors(
		interceptor.Recovery(log),
		interceptor.Logging(log),
		interceptor.Errors(log),
		interceptor.Timeout(cfg.HTTP.RequestTimeout),
	))

	for _, module := range registry(deps) {
		if !cfg.Modules.IsEnabled(module.Name()) {
			log.Info("module disabled", "module", module.Name())
			continue
		}
		module.Routes(router)
		if seeder, ok := module.(modules.Seeder); ok && cfg.Database.RunSeeders {
			if err := seeder.Seed(ctx); err != nil {
				return fmt.Errorf("seed module %s: %w", module.Name(), err)
			}
		}
		log.Info("module enabled", "module", module.Name())
	}

	srv := server.New(cfg, mux, router, map[string]server.ReadinessCheck{
		"postgres": db.Ping,
		"redis":    appCache.Ping,
	})

	serveErr := make(chan error, 1)
	go func() {
		log.Info("api listening", "address", srv.Addr, "env", cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
		close(serveErr)
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	slog.Info("server stopped")
	return nil
}
