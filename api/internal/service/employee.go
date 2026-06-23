package service

import (
	"context"
	"encoding/json"
	"slices"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"
)

type EmployeeService struct {
	queries *queries.Queries
}

func NewEmployeeService(q *queries.Queries) *EmployeeService {
	return &EmployeeService{queries: q}
}

func (s *EmployeeService) Get(ctx context.Context, id int32, f EmployeeFilter) (*domain.Employee, error) {
	includeProjects := slices.Contains(f.Include, "projects")
	employeeSql, err := s.queries.EmployeeSelect(ctx, queries.EmployeeSelectParams{
		ID:              id,
		IncludeProjects: includeProjects,
	})
	if err != nil {
		return nil, err
	}

	return s.employeeSqlToDomain(&employeeSql)
}

func (s *EmployeeService) Create(ctx context.Context, cr EmployeeCreate) error {
	_, err := s.queries.EmployeeInsert(ctx, queries.EmployeeInsertParams{
		Name:         cr.Name,
		Email:        cr.Email,
		IDMattermost: cr.IDMattermost,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *EmployeeService) List(ctx context.Context, f EmployeesFilter) ([]domain.Employee, error) {
	includeProjects := slices.Contains(f.Include, "projects")
	employeesSql, err := s.queries.EmployeeSelectMany(ctx, queries.EmployeeSelectManyParams{
		IncludeProjects: includeProjects,
		Limit:           int32(f.Limit),
		Offset:          int32(f.Offset),
	})
	if err != nil {
		return nil, err
	}

	return s.employeesSqlToDomain(employeesSql)
}

// TODO: partial update
func (s *EmployeeService) Update(ctx context.Context, id int32, upd EmployeeUpdate) error {
	_, err := s.queries.EmployeeUpdate(ctx, queries.EmployeeUpdateParams{
		Name:         *upd.Name,
		Email:        *upd.Email,
		IDMattermost: *upd.IDMattermost,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *EmployeeService) Delete(ctx context.Context, id int32) error {
	_, err := s.queries.EmployeeDelete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *EmployeeService) employeeSqlToDomain(employeeSql *queries.EmployeeSelectRow) (*domain.Employee, error) {
	var projects []domain.Project
	err := json.Unmarshal(employeeSql.Projects, &projects)
	if err != nil {
		return nil, err
	}

	emp := domain.Employee{
		ID:           employeeSql.ID,
		Name:         employeeSql.Name,
		Email:        employeeSql.Email,
		IDMattermost: employeeSql.IDMattermost,
		CreatedAt:    employeeSql.CreatedAt.Time,
		UpdatedAt:    employeeSql.UpdatedAt.Time,
		Projects:     projects,
	}

	return &emp, nil
}

func (s *EmployeeService) employeesSqlToDomain(employeesSql []queries.EmployeeSelectManyRow) ([]domain.Employee, error) {
	employees := make([]domain.Employee, len(employeesSql))

	for i, e := range employeesSql {
		var projects []domain.Project
		err := json.Unmarshal(employeesSql[i].Projects, &projects)
		if err != nil {
			return nil, err
		}

		employees[i] = domain.Employee{
			ID:           e.ID,
			Name:         e.Name,
			Email:        e.Email,
			IDMattermost: e.IDMattermost,
			CreatedAt:    e.CreatedAt.Time,
			UpdatedAt:    e.UpdatedAt.Time,
			Projects:     projects,
		}
	}

	return employees, nil
}
