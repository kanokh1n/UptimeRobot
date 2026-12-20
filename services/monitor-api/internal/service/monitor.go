package service

import (
	"net/url"

	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/model"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/repository"
)

type MonitorService struct {
	repo *repository.MonitorRepository
}

func NewMonitorService(repo *repository.MonitorRepository) *MonitorService {
	return &MonitorService{
		repo: repo,
	}
}

func (srv *MonitorService) Create(req model.MonitorRequest) (model.Monitor, error) {
	u := req.URL
	interval := req.Interval

	parsedURL, err := url.ParseRequestURI(u)
	if err != nil {
		return model.Monitor{}, ErrInvalidURL
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return model.Monitor{}, ErrInvalidURL
	}

	if parsedURL.Host == "" {
		return model.Monitor{}, ErrInvalidURL
	}

	if interval <= 0 {
		return model.Monitor{}, ErrInvalidInterval
	}

	monitor := model.Monitor{
		URL:      u,
		Interval: interval,
	}

	monitor, err = srv.repo.Create(monitor)
	if err != nil {
		return model.Monitor{}, err
	}

	return monitor, nil
}

func (srv *MonitorService) GetAll() ([]model.Monitor, error) {
	monitors, err := srv.repo.GetAll()
	if err != nil {
		return nil, err
	}
	return monitors, nil
}

func (srv *MonitorService) Delete(id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}

	err := srv.repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}

func (srv *MonitorService) GetByID(id int64) (model.Monitor, error) {
	if id <= 0 {
		return model.Monitor{}, ErrInvalidID
	}

	monitor, err := srv.repo.GetByID(id)
	if err != nil {
		return model.Monitor{}, err
	}

	return monitor, nil
}
