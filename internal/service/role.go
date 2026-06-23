package service

import (
	"context"
	"errors"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type RoleService struct {
	queries *queries.Queries
}

func NewRoleService(q *queries.Queries) *RoleService {
	return &RoleService{queries: q}
}

func (s *RoleService) Get(ctx context.Context, id int32) (*domain.Role, error) {
	roleSql, err := s.queries.RoleSelect(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, err
	}

	role := s.roleSqlToDomain(&roleSql)
	return &role, nil
}

func (s *RoleService) Create(ctx context.Context, cr RoleCreate) error {
	_, err := s.queries.RoleInsert(ctx, cr.Name)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrRoleNameExists
		}
		return err
	}

	return nil
}

func (s *RoleService) List(ctx context.Context, f RoleFilter) ([]domain.Role, error) {
	rolesSql, err := s.queries.RoleSelectMany(ctx, queries.RoleSelectManyParams{
		Limit:  int32(f.Limit),
		Offset: int32(f.Offset),
	})
	if err != nil {
		return nil, err
	}

	return s.rolesSqlToDomain(rolesSql), nil
}

func (s *RoleService) Update(ctx context.Context, id int32, upd RoleUpdate) error {
	name := ""
	if upd.Name != nil {
		name = *upd.Name
	}

	_, err := s.queries.RoleUpdate(ctx, queries.RoleUpdateParams{
		ID:   id,
		Name: name,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRoleNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrRoleNameExists
		}
		return err
	}

	return nil
}

func (s *RoleService) Delete(ctx context.Context, id int32) error {
	rows, err := s.queries.RoleDelete(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrRoleNotFound
	}

	return nil
}

func (s *RoleService) rolesSqlToDomain(rolesSql []queries.TRole) []domain.Role {
	roles := make([]domain.Role, len(rolesSql))

	for i, r := range rolesSql {
		roles[i] = s.roleSqlToDomain(&r)
	}

	return roles
}

func (s *RoleService) roleSqlToDomain(roleSql *queries.TRole) domain.Role {
	return domain.Role{
		ID:   roleSql.ID,
		Name: roleSql.Name,
	}
}
