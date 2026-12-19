package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/handler"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/repository"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/service"
)

func main() {
	log.Println("Starting server...")

	monitorRepo := repository.NewMonitorRepository()

	monitorSrv := service.NewMonitorService(monitorRepo)

	monitorHandler := handler.NewMonitorHandler(monitorSrv)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
			log.Printf("health: encode response: %v", err)
		}
	})
	monitorHandler.RegisterRoutes(mux)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
