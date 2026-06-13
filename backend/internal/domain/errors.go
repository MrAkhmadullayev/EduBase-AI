package domain

import "errors"

var (
	ErrConflict      = errors.New("resource already exists")
	ErrForbidden     = errors.New("forbidden")
	ErrInvalidInput  = errors.New("invalid input")
	ErrNotFound      = errors.New("resource not found")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrConfigMissing = errors.New("required system configuration is missing")
)
