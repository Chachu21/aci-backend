package repositories

import "errors"

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("user already exists")
	ErrTokenNotFound = errors.New("password reset token not found or expired")
)
