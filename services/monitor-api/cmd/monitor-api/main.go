package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/config"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/handler"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/repository"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/service"
)

func main() {
	log.Println("Starting server...")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Unable to load config file: %v", err)
	}

	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DatabaseUser, cfg.DatabasePassword),
		Host:   net.JoinHostPort(cfg.DatabaseHost, cfg.DatabasePort),
		Path:   cfg.DatabaseName,
	}

	ctx := context.Background()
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

	monitorHandler := handler.NewMonitorHandler(monitorSrv)

	mux := http.NewServeMux()

	handler.NewHealthHandler(pool).RegisterRoutes(mux)
	monitorHandler.RegisterRoutes(mux)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
