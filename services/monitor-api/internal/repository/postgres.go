package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kanokh1n/UptimeRobot/services/monitor-api/internal/model"
)

type PostgresMonitorRepository struct {
	db *pgxpool.Pool
}

func NewPostgresMonitorRepository(db *pgxpool.Pool) *PostgresMonitorRepository {
	return &PostgresMonitorRepository{
		db: db,
	}
}

func (r *PostgresMonitorRepository) GetByID(ctx context.Context, id int64) (model.Monitor, error) {
	var m model.Monitor

	err := r.db.QueryRow(ctx,
		`SELECT id, url, interval, created_at, updated_at FROM monitors WHERE id = $1`, id).Scan(&m.ID, &m.URL, &m.Interval, &m.CreatedAt, &m.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Monitor{}, ErrNotFound
	}

	if err != nil {
		return model.Monitor{}, err
	}

	return m, nil
}

func (r *PostgresMonitorRepository) Update(ctx context.Context, monitor model.Monitor) (model.Monitor, error) {
	err := r.db.QueryRow(ctx,
		`UPDATE monitors SET url = $1, interval = $2, updated_at = NOW() WHERE id = $3 RETURNING id, url, interval, created_at, updated_at`,
		monitor.URL, monitor.Interval, monitor.ID).Scan(&monitor.ID, &monitor.URL, &monitor.Interval, &monitor.CreatedAt, &monitor.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Monitor{}, ErrNotFound
	}
	if err != nil {
		return model.Monitor{}, err
	}
	return monitor, nil
}

func (r *PostgresMonitorRepository) Create(ctx context.Context, monitor model.Monitor) (model.Monitor, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO monitors (url, interval) VALUES ($1, $2) RETURNING id, url, interval, created_at, updated_at`,
		monitor.URL, monitor.Interval).Scan(&monitor.ID, &monitor.URL, &monitor.Interval, &monitor.CreatedAt, &monitor.UpdatedAt)
	if err != nil {
		return model.Monitor{}, err
	}
	return monitor, nil
}

func (r *PostgresMonitorRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM monitors WHERE id = $1`, id)

	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *PostgresMonitorRepository) GetAll(ctx context.Context) ([]model.Monitor, error) {
	monitors := make([]model.Monitor, 0)

	rows, err := r.db.Query(ctx,
		`SELECT id, url, interval, created_at, updated_at FROM monitors ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m model.Monitor
		if err := rows.Scan(&m.ID, &m.URL, &m.Interval, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		monitors = append(monitors, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return monitors, nil
}
