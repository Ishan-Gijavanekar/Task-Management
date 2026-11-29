package domain

import "errors"

var (
	ErrInvalidArgument = errors.New("wrror Invalid Argument")
	ErrNotFound        = errors.New("error not found")
	ErrInvalidCursor   = errors.New("error pagination count")
	ErrConflict        = errors.New("error conflict")
)
