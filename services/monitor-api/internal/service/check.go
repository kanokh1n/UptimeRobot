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

func (srv *MonitorService) StartCheck(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	err := srv.Check(ctx)
	if err != nil {
		slog.Error("failed to access monitors: ", slog.Any("err", err))
	}
	for {
		select {
		case <-ticker.C:
			err = srv.Check(ctx)
			if err != nil {
				slog.Error("failed to access monitors: ", slog.Any("err", err))
			}
		case <-ctx.Done():
			slog.Info("проверки остановлены")
			return
		}
	}
}

func (srv *MonitorService) Check(ctx context.Context) error {
	monitors, err := srv.Accessibility(ctx)
	if err != nil {
		return err
	}

	srv.mu.Lock()
	srv.last = monitors
	srv.mu.Unlock()
	slog.Info("сайты проверены", slog.Int("count", len(monitors)))
	return nil
}

func (srv *MonitorService) LastResults(ctx context.Context) ([]model.MonitorAccessResponse, error) {
	srv.mu.Lock()
	defer srv.mu.Unlock()
	monitors := srv.last
	return monitors, nil
}
