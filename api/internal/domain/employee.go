package domain

import (
	"time"
)

type Employee struct {
	ID           int32
	Name         string
	Email        string
	IDMattermost string
	Tags         []EmployeeTag
	Teams        []Team
	Projects     []Project
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type EmployeeWithProjects struct {
	ID           int32
	Name         string
	Email        string
	IDMattermost string
	Projects     []Project
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type EmployeeWithRole struct {
	ID           int32
	Name         string
	Email        string
	IDMattermost string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
