package service

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/model"
)

var client = &http.Client{Timeout: 5 * time.Second}

func (srv *MonitorService) Accessibility(ctx context.Context) ([]model.MonitorAccessResponse, error) {
	var wg sync.WaitGroup
	monitors, err := srv.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	mar := make([]model.MonitorAccessResponse, len(monitors))

	for i, monitor := range monitors {
		wg.Go(func() {
			mar[i] = model.MonitorAccessResponse{
				URL:    monitor.URL,
				Status: IsUp(monitor.URL)}
		})
	}
	wg.Wait()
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

func (srv *MonitorService) StartCheck() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		slog.Info("проверяю сайты")
	}
}
