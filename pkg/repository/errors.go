package repository

import (
	"errors"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrListNotFound = errors.New("list not found")
	ErrItemNotFound = errors.New("item not found")
)
