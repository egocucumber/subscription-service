package domain

import "errors"

var (
	ErrNotFound       = errors.New("subscription not found")
	ErrEndBeforeStart = errors.New("end_date must not be before start_date")
)
