package repository

import (
	"sort"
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
	now := time.Now()
	monitor.CreatedAt = now
	monitor.UpdatedAt = now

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
	sort.Slice(monitors, func(i, j int) bool { return monitors[i].ID < monitors[j].ID })
	return monitors, nil
}

func (r *MonitorRepository) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.data[id]; !ok {
		return ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func (r *MonitorRepository) GetByID(id int64) (model.Monitor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	monitor, ok := r.data[id]
	if !ok {
		return model.Monitor{}, ErrNotFound
	}
	return monitor, nil
}

func (r *MonitorRepository) Update(id int64, monitor model.Monitor) (model.Monitor, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return model.Monitor{}, ErrNotFound
	}

	monitor.CreatedAt = r.data[id].CreatedAt
	monitor.UpdatedAt = time.Now()

	r.data[id] = monitor
	return monitor, nil
}
