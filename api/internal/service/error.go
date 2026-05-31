package service

import "errors"

var (
	ErrEmployeeNotFound     = errors.New("employee not found")
	ErrEmployeeEmailExists  = errors.New("employee email already registered")
	ErrProjectNotFound      = errors.New("project not found")
	ErrProjectNameExists    = errors.New("project name already exists")
	ErrRoleNotFound         = errors.New("role not found")
	ErrRoleNameExists       = errors.New("role name already exists")
	ErrRelationNotFound     = errors.New("relation not found")
	ErrRelationNameExists   = errors.New("relation name already exists")
)
