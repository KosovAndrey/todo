package service

import "errors"

var (
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrInvalidToken         = errors.New("invalid token")
	ErrInvalidSigningMethod = errors.New("invalid signing method")
	ErrInvalidTokenClaims   = errors.New("token claims are not of type *tokenClaims")
	ErrListNotFound         = errors.New("list not found")
	ErrItemNotFound         = errors.New("item not found")
)
