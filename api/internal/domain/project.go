package domain

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Project struct {
	ID        int32              `json:"id"`
	Name      string             `json:"name"`
	StartedAt pgtype.Timestamptz `json:"started_at"`
	EndedAt   pgtype.Timestamptz `json:"ended_at"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

type ProjectWithEmployees struct {
	ID        int32              `json:"id"`
	Name      string             `json:"name"`
	StartedAt pgtype.Timestamptz `json:"started_at"`
	EndedAt   pgtype.Timestamptz `json:"ended_at"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Employees []EmployeeWithRole `json:"employees"`
}
