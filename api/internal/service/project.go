package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type ProjectService struct {
	queries *queries.Queries
}

func NewProjectService(q *queries.Queries) *ProjectService {
	return &ProjectService{queries: q}
}

func (s *ProjectService) Get(ctx context.Context, id int32) (*domain.Project, error) {
	proj, err := s.queries.ProjectSelect(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	return &domain.Project{
		ID:        proj.ID,
		Name:      proj.Name,
		CreatedAt: proj.CreatedAt.Time,
		UpdatedAt: proj.UpdatedAt.Time,
	}, nil
}

func (s *ProjectService) GetWithEmployees(ctx context.Context, id int32) (*domain.ProjectWithEmployees, error) {
	proj, err := s.queries.ProjectSelectWithEmployees(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	var employees []domain.EmployeeWithRole
	err = json.Unmarshal(proj.Employees, &employees)
	if err != nil {
		return nil, err
	}

	return &domain.ProjectWithEmployees{
		ID:        proj.ID,
		Name:      proj.Name,
		StartedAt: proj.StartedAt,
		EndedAt:   proj.EndedAt,
		CreatedAt: proj.CreatedAt.Time,
		UpdatedAt: proj.UpdatedAt.Time,
		Employees: employees,
	}, nil
}

func (s *ProjectService) Create(ctx context.Context, cr ProjectCreate) error {
	_, err := s.queries.ProjectInsert(ctx, cr.Name)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrProjectNameExists
		}
		return err
	}

	return nil
}

func (s *ProjectService) List(ctx context.Context, f ProjectFilter) ([]domain.Project, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *ProjectService) Update(ctx context.Context, id int32, upd ProjectUpdate) error {
	name := ""
	if upd.Name != nil {
		name = *upd.Name
	}

	_, err := s.queries.ProjectUpdate(ctx, queries.ProjectUpdateParams{
		ID:   id,
		Name: name,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrProjectNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrProjectNameExists
		}
		return err
	}

	return nil
}

func (s *ProjectService) Delete(ctx context.Context, id int32) error {
	rows, err := s.queries.ProjectDelete(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrProjectNotFound
	}

	return nil
}
