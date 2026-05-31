package controller

import "errors"

var (
	ErrNotImplemented = errors.New("not implemented")
	ErrIdRequired     = errors.New("id is required")
	ErrBadId          = errors.New("invalid id")
)

var (
	MsgEmployeeIdError     = "employee id must be a valid integer"
	MsgProjectIdError      = "project id must be a valid integer"
	MsgRoleIdError         = "role id must be a valid integer"
	MsgRelationIdError     = "relation id must be a valid integer"
	MsgInternalServerError = "internal server error"
)
