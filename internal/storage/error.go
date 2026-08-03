package storage

import "errors"

var (
	ErrDuplicate = errors.New("duplicate")
	ErrNotFound  = errors.New("entity not found")
	ErrConflict  = errors.New("entity conflict")
)
