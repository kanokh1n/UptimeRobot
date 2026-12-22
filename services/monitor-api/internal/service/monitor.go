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
	err := validate(req.Interval, req.URL)
	if err != nil {
		return model.Monitor{}, err
	}

	monitor := model.Monitor{
		URL:      req.URL,
		Interval: req.Interval,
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

func (srv *MonitorService) Update(id int64, req model.MonitorRequest) (model.Monitor, error) {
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

	monitor, err = srv.repo.Update(id, monitor)
	if err != nil {
		return model.Monitor{}, err
	}
	return monitor, nil
}

func validate(interval int, u string) error {
	parsedURL, err := url.ParseRequestURI(u)
	if err != nil {
		return ErrInvalidURL
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return ErrInvalidURL
	}

	if interval <= 0 {
		return ErrInvalidInterval
	}

	return nil
}
