package repository

import (
	"sync"
	"time"

	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/model"
)

type MonitorRepository struct {
	mu     sync.RWMutex
	data   map[int64]model.Monitor
	nextID int64
}

func NewMonitorRepository() *MonitorRepository {
	return &MonitorRepository{
		mu:     sync.RWMutex{},
		data:   make(map[int64]model.Monitor),
		nextID: 1,
	}
}

func (r *MonitorRepository) Create(monitor model.Monitor) (model.Monitor, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	monitor.ID = r.nextID
	monitor.CreatedAt = time.Now()

	r.data[monitor.ID] = monitor
	r.nextID++

	return monitor, nil
}

func (r *MonitorRepository) GetAll() ([]model.Monitor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	monitors := make([]model.Monitor, 0, len(r.data))

	for _, monitor := range r.data {
		monitors = append(monitors, monitor)
	}
	return monitors, nil
}
