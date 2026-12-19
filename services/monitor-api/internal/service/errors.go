package service

import "errors"

var (
	ErrInvalidURL      = errors.New(`invalid URL`)
	ErrInvalidInterval = errors.New(`invalid interval`)
)
