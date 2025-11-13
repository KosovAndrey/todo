package handler

import "errors"

var (
	ErrUserIDNotFound    = errors.New("user id not found")
	ErrInvalidUserIDType = errors.New("user id is of invalid type")
)
