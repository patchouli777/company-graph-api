package service

import (
	"context"
	"errors"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type RelationService struct {
	queries *queries.Queries
}

func NewRelationService(q *queries.Queries) *RelationService {
	return &RelationService{queries: q}
}

func (s *RelationService) Get(ctx context.Context, id int32) (*domain.Relation, error) {
	rel, err := s.queries.RelationSelect(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRelationNotFound
		}
		return nil, err
	}

	relation := s.relationSqlToDomain(&rel)
	return &relation, nil
}

func (s *RelationService) Create(ctx context.Context, cr RelationCreate) error {
	_, err := s.queries.RelationInsert(ctx, cr.Name)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrRelationNameExists
		}
		return err
	}

	return nil
}

func (s *RelationService) List(ctx context.Context, f RelationFilter) ([]domain.Relation, error) {
	relationsSql, err := s.queries.RelationSelectMany(ctx, queries.RelationSelectManyParams{
		Limit:  int32(f.Limit),
		Offset: int32(f.Offset),
	})
	if err != nil {
		return nil, err
	}

	return s.relationsSqlToDomain(relationsSql), nil
}

func (s *RelationService) Update(ctx context.Context, id int32, upd RelationUpdate) error {
	name := ""
	if upd.Name != nil {
		name = *upd.Name
	}

	_, err := s.queries.RelationUpdate(ctx, queries.RelationUpdateParams{
		ID:   id,
		Name: name,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRelationNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrRelationNameExists
		}
		return err
	}

	return nil
}

func (s *RelationService) Delete(ctx context.Context, id int32) error {
	rows, err := s.queries.RelationDelete(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrRelationNotFound
	}

	return nil
}

func (s *RelationService) relationSqlToDomain(relationSql *queries.TRelation) domain.Relation {
	return domain.Relation{
		ID:   relationSql.ID,
		Name: relationSql.Name,
	}
}

func (s *RelationService) relationsSqlToDomain(relationsSql []queries.TRelation) []domain.Relation {
	relations := make([]domain.Relation, len(relationsSql))

	for i, r := range relationsSql {
		relations[i] = s.relationSqlToDomain(&r)
	}

	return relations
}
