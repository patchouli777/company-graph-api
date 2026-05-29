package service

import (
	"context"
	"fmt"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"
)

type EmployeeService struct {
	queries *queries.Queries
}

func NewEmployeeService(q *queries.Queries) *EmployeeService {
	return &EmployeeService{queries: q}
}

func (s *EmployeeService) Get(ctx context.Context, id int32) (*domain.Employee, error) {
	emp, err := s.queries.EmployeeSelect(ctx, id)
	if err != nil {
		return nil, err
	}

	return &domain.Employee{
		ID:           emp.ID,
		Name:         emp.Name,
		Email:        emp.Email,
		IDMattermost: emp.IDMattermost,
		CreatedAt:    emp.CreatedAt.Time,
		UpdatedAt:    emp.UpdatedAt.Time,
	}, nil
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
	return nil, fmt.Errorf("not implemented")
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
