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
}

type Project struct {
	ID        int32
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Role struct {
	ID        int32
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Relation struct {
	ID        int32
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// EmployeeProject represents the many-to-many relationship between employees and projects
type EmployeeProject struct {
	IDEmployee int32
	IDProject  int32
	Role       int32
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// EmployeeRelation represents relationships between employees within a specific project
type EmployeeRelation struct {
	IDEmployee1 int32
	IDEmployee2 int32
	IDRelation  int32
	IDProject   int32
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
