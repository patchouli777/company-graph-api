package service

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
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

func (s *ProjectService) Get(ctx context.Context, id int32, params ProjectFilter) (*domain.Project, error) {
	includeEmployees := slices.Contains(params.Include, "employees")

	proj, err := s.queries.ProjectSelect(ctx, queries.ProjectSelectParams{
		ID:               id,
		IncludeEmployees: includeEmployees,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	var employees []domain.EmployeeWithRole
	if includeEmployees && len(proj.Employees) != 0 {
		err = json.Unmarshal(proj.Employees, &employees)
		if err != nil {
			return nil, err
		}
	}

	return &domain.Project{
		ID:        proj.ID,
		Name:      proj.Name,
		StartedAt: proj.StartedAt,
		EndedAt:   proj.EndedAt,
		CreatedAt: proj.CreatedAt.Time,
		UpdatedAt: proj.UpdatedAt.Time,
		Employees: employees,
	}, nil
}

func (s *ProjectService) List(ctx context.Context, f ProjectsFilter) ([]domain.Project, error) {
	includeEmployees := slices.Contains(f.Include, "employees")

	projectsSql, err := s.queries.ProjectSelectMany(ctx, queries.ProjectSelectManyParams{
		Limit:            int32(f.Limit),
		Offset:           int32(f.Offset),
		IncludeEmployees: includeEmployees,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	projects := make([]domain.Project, len(projectsSql))
	for i, pr := range projectsSql {
		var employees []domain.EmployeeWithRole
		if includeEmployees {
			if len(pr.Employees) == 0 {
				continue
			}

			err = json.Unmarshal(pr.Employees, &employees)
			if err != nil {
				return nil, err
			}
		}

		projects[i] = domain.Project{
			ID:        pr.ID,
			Name:      pr.Name,
			StartedAt: pr.StartedAt,
			EndedAt:   pr.EndedAt,
			Employees: employees,

			CreatedAt: pr.CreatedAt.Time,
			UpdatedAt: pr.UpdatedAt.Time,
		}
	}

	return projects, nil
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
