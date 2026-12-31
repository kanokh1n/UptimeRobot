package model

import "time"

type Monitor struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Interval  int       `json:"interval"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MonitorRequest struct {
	URL      string `json:"url"`
	Interval int    `json:"interval"`
}

type MonitorAccessResponse struct {
	URL    string `json:"url"`
	Status bool   `json:"status"`
}
