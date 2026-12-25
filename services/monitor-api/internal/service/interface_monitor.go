package service

import (
	"context"

	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/model"
)

type MonitorRepository interface {
	Create(ctx context.Context, monitor model.Monitor) (model.Monitor, error)
	GetByID(ctx context.Context, id int64) (model.Monitor, error)
	GetAll(ctx context.Context) ([]model.Monitor, error)
	Update(ctx context.Context, monitor model.Monitor) (model.Monitor, error)
	Delete(ctx context.Context, id int64) error
}
