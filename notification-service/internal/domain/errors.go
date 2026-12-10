package domain

import "errors"

var (
	ErrInvalidArgument = errors.New("invalid argument")
	ErrNotFound        = errors.New("not found")
	ErrInvalidCursor   = errors.New("invalid cursor")
	ErrConflict        = errors.New("conflict")
)
