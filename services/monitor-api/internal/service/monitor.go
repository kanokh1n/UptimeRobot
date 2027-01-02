package service

import (
	"context"
	"sync"

	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/model"
)

type MonitorService struct {
	mu   sync.Mutex
	last []model.MonitorAccessResponse
	repo MonitorRepository
}

func NewMonitorService(repo MonitorRepository) *MonitorService {
	return &MonitorService{
		repo: repo,
	}
}

func (srv *MonitorService) Create(ctx context.Context, req model.MonitorRequest) (model.Monitor, error) {
	err := validate(req.Interval, req.URL)
	if err != nil {
		return model.Monitor{}, err
	}

	monitor := model.Monitor{
		URL:      req.URL,
		Interval: req.Interval,
	}

	monitor, err = srv.repo.Create(ctx, monitor)
	if err != nil {
		return model.Monitor{}, err
	}

	return monitor, nil
}

func (srv *MonitorService) GetAll(ctx context.Context) ([]model.Monitor, error) {
	monitors, err := srv.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return monitors, nil
}

func (srv *MonitorService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}

	err := srv.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (srv *MonitorService) GetByID(ctx context.Context, id int64) (model.Monitor, error) {
	if id <= 0 {
		return model.Monitor{}, ErrInvalidID
	}

	monitor, err := srv.repo.GetByID(ctx, id)
	if err != nil {
		return model.Monitor{}, err
	}

	return monitor, nil
}

func (srv *MonitorService) Update(ctx context.Context, id int64, req model.MonitorRequest) (model.Monitor, error) {
	if id <= 0 {
		return model.Monitor{}, ErrInvalidID
	}

	err := validate(req.Interval, req.URL)
	if err != nil {
		return model.Monitor{}, err
	}

	monitor := model.Monitor{
		ID:       id,
		URL:      req.URL,
		Interval: req.Interval,
	}

	monitor, err = srv.repo.Update(ctx, monitor)
	if err != nil {
		return model.Monitor{}, err
	}
	return monitor, nil
}
