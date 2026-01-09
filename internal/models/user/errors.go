package user

import "errors"

var (
	ErrUserNotFound      = errors.New("User Not Found")
	ErrUserAlreadyExists = errors.New("User Already Exist")
)
