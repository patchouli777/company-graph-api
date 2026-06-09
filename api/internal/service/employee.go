package service

import (
	"context"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/mapper"
	"tr-api/internal/external/postgres/queries"
)

type EmployeeService struct {
	queries *queries.Queries
}

func NewEmployeeService(q *queries.Queries) *EmployeeService {
	return &EmployeeService{queries: q}
}

func (s *EmployeeService) Get(ctx context.Context, id int32) (*domain.Employee, error) {
	employeeSql, err := s.queries.EmployeeSelectFull(ctx, id)
	if err != nil {
		return nil, err
	}

	return mapper.EmployeeSqlToDomain(&employeeSql)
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

func (s *EmployeeService) List(ctx context.Context, f EmployeeFilter) ([]domain.Employee, error) {
	employeesSql, err := s.queries.EmployeeSelectManyWithProjects(ctx, queries.EmployeeSelectManyWithProjectsParams{
		Limit:  int32(f.Limit),
		Offset: int32(f.Offset),
	})
	if err != nil {
		return nil, err
	}

	return mapper.EmployeesSqlToDomain(employeesSql)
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
