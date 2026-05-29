package controller

import "errors"

var (
	ErrNotImplemented = errors.New("not implemented")
	ErrIdRequired     = errors.New("id is required")
	ErrBadId          = errors.New("invalid id")
)

var (
	MsgEmployeeIdError     = "employee id must be a valid integer"
	MsgInternalServerError = "internal server error"
)
