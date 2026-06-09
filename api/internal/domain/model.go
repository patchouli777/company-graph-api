package domain

import (
	"time"
)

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
