package user

import "errors"

// Sentinel errors — identical to the Mongo version.
// The handler maps these to HTTP status codes; the service and repository
// just return them. Neither layer knows what HTTP status code they'll become.
var (
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidUserID      = errors.New("invalid user id")
)
