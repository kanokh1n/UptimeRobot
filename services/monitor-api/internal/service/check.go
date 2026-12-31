package service

import (
	"context"
	"net/http"
	"time"

	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/model"
)

var client = &http.Client{Timeout: 5 * time.Second}

func (srv *MonitorService) Accessibility(ctx context.Context) ([]model.MonitorAccessResponse, error) {
	monitors, err := srv.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	mar := make([]model.MonitorAccessResponse, 0, len(monitors))

	for _, monitor := range monitors {
		mar = append(mar, model.MonitorAccessResponse{
			URL:    monitor.URL,
			Status: IsUp(monitor.URL),
		})
	}
	return mar, nil
}

func IsUp(url string) bool {
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
