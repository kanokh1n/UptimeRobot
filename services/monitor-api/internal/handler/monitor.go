package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/model"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/service"
)

type MonitorHandler struct {
	srv *service.MonitorService
}

func NewMonitorHandler(srv *service.MonitorService) *MonitorHandler {
	return &MonitorHandler{
		srv: srv,
	}
}

func (h *MonitorHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /monitors", h.Create)
	mux.HandleFunc("GET /monitors", h.List)
}

func (h *MonitorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.MonitorRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	monitor, err := h.srv.Create(req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidURL), errors.Is(err, service.ErrInvalidInterval):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusCreated, monitor)
}

func (h *MonitorHandler) List(w http.ResponseWriter, r *http.Request) {
	monitors, err := h.srv.GetAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, monitors)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
