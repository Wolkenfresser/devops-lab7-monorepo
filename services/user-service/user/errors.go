package user

import "errors"

var (
	ErrUserNotFound = errors.New("user not found")
	ErrCmdRepo      = errors.New("unable to command repository")
)
