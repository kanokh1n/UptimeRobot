package model

import "time"

type Monitor struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Interval  int       `json:"interval"`
	CreatedAt time.Time `json:"created_at"`
}

type MonitorRequest struct {
	URL      string `json:"url"`
	Interval int    `json:"interval"`
}
