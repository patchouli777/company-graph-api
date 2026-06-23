package service

import (
	"context"
	"errors"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type EmployeeTagService struct {
	queries *queries.Queries
}

func NewEmployeeTagService(q *queries.Queries) *EmployeeTagService {
	return &EmployeeTagService{queries: q}
}

func (s *EmployeeTagService) Get(ctx context.Context, id int32) (*domain.EmployeeTag, error) {
	tagSql, err := s.queries.EmployeeTagSelect(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEmployeeTagNotFound
		}
		return nil, err
	}

	tag := s.employeeTagSqlToDomain(&tagSql)
	return &tag, nil
}

func (s *EmployeeTagService) Create(ctx context.Context, cr EmployeeTagCreate) error {
	_, err := s.queries.EmployeeTagInsert(ctx, cr.Name)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrEmployeeTagNameExists
		}
		return err
	}

	return nil
}

func (s *EmployeeTagService) List(ctx context.Context, f EmployeeTagFilter) ([]domain.EmployeeTag, error) {
	employeeTagsSql, err := s.queries.EmployeeTagSelectMany(ctx, queries.EmployeeTagSelectManyParams{
		Limit:  int32(f.Limit),
		Offset: int32(f.Offset),
	})
	if err != nil {
		return nil, err
	}

	return s.employeeTagsSqlToDomain(employeeTagsSql), nil
}

func (s *EmployeeTagService) Update(ctx context.Context, id int32, upd EmployeeTagUpdate) error {
	name := ""
	if upd.Name != nil {
		name = *upd.Name
	}

	_, err := s.queries.EmployeeTagUpdate(ctx, queries.EmployeeTagUpdateParams{
		ID:   id,
		Name: name,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEmployeeTagNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrEmployeeTagNameExists
		}
		return err
	}

	return nil
}

func (s *EmployeeTagService) Delete(ctx context.Context, id int32) error {
	rows, err := s.queries.EmployeeTagDelete(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrEmployeeTagNotFound
	}

	return nil
}

func (s *EmployeeTagService) employeeTagsSqlToDomain(tagsSql []queries.TTag) []domain.EmployeeTag {
	tags := make([]domain.EmployeeTag, len(tagsSql))

	for i, r := range tagsSql {
		tags[i] = s.employeeTagSqlToDomain(&r)
	}

	return tags
}

func (s *EmployeeTagService) employeeTagSqlToDomain(tagSql *queries.TTag) domain.EmployeeTag {
	return domain.EmployeeTag{
		ID:   tagSql.ID,
		Name: tagSql.Name,
	}
}
