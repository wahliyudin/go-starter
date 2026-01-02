package util

import "errors"

var (
    ErrNotFound           = errors.New("not found")
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrEmailAlreadyExists = errors.New("email already exists")
)
