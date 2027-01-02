package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/handler"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/repository"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/service"
)

func run(ctx context.Context, cfg config) error {
	wg := sync.WaitGroup{}

	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DatabaseUser, cfg.DatabasePassword),
		Host:   net.JoinHostPort(cfg.DatabaseHost, cfg.DatabasePort),
		Path:   cfg.DatabaseName,
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn.String())
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctxTimeout); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	monitorRepo := repository.NewPostgresMonitorRepository(pool)

	monitorSrv := service.NewMonitorService(monitorRepo)

	wg.Go(func(){
		monitorSrv.StartCheck(ctx)
	})

	monitorHandler := handler.NewMonitorHandler(monitorSrv)

	mux := http.NewServeMux()

	handler.NewHealthHandler(pool).RegisterRoutes(mux)
	monitorHandler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: mux,
	}

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", cfg.HTTPAddr)
	if err != nil {
		slog.Error("failed to listen on http addr", slog.String("addr", cfg.HTTPAddr), slog.Any("err", err))
		return err
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(ln)
	}()
	slog.Info("server listening", slog.String("addr", cfg.HTTPAddr))

	select {
	case <-ctx.Done():
		slog.Info("server shutdown requested")
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server server error", slog.Any("err", err))
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", slog.Any("err", err))
		return err
	}

	wg.Wait()
	slog.Info("server shutdown complete")
	return nil
}
