package controller

import "errors"

var (
	ErrInvalidJSON           = errors.New("invalid json")
	ErrNotImplemented        = errors.New("not implemented")
	ErrIdRequired            = errors.New("id is required")
	ErrBadId                 = errors.New("invalid id")
	ErrEmployeeNameRequired  = errors.New("name is required")
	ErrEmployeeEmailRequired = errors.New("email is required")
	ErrProjectNameRequired   = errors.New("project name is required")
	ErrRelationNameRequired  = errors.New("relation name is required")
	ErrRoleNameRequired      = errors.New("role name is required")
)

var (
	MsgEmployeeIdError     = "employee id must be a valid integer"
	MsgProjectIdError      = "project id must be a valid integer"
	MsgRoleIdError         = "role id must be a valid integer"
	MsgRelationIdError     = "relation id must be a valid integer"
	MsgInternalServerError = "internal server error"
)
