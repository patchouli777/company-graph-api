package domain

import (
	"time"
)

type Employee struct {
	ID           int32
	Name         string
	Email        string
	IDMattermost string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Projects     []Project
}

type EmployeeWithProjects struct {
	ID           int32
	Name         string
	Email        string
	IDMattermost string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Projects     []Project
}

type EmployeeWithRole struct {
	ID           int32
	Name         string
	Email        string
	IDMattermost string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Role         string
}
