package service

import (
	"context"
	"errors"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type TeamService struct {
	queries *queries.Queries
}

func NewTeamService(q *queries.Queries) *TeamService {
	return &TeamService{queries: q}
}

func (s *TeamService) Get(ctx context.Context, id int32) (*domain.Team, error) {
	teamSql, err := s.queries.TeamSelect(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTeamNotFound
		}
		return nil, err
	}

	team := s.teamSqlToDomain(&teamSql)
	return &team, nil
}

func (s *TeamService) Create(ctx context.Context, cr TeamCreate) error {
	_, err := s.queries.TeamInsert(ctx, cr.Name)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrTeamNameExists
		}
		return err
	}

	return nil
}

func (s *TeamService) List(ctx context.Context, f TeamFilter) ([]domain.Team, error) {
	teamsSql, err := s.queries.TeamSelectMany(ctx, queries.TeamSelectManyParams{
		Limit:  int32(f.Limit),
		Offset: int32(f.Offset),
	})
	if err != nil {
		return nil, err
	}

	return s.teamsSqlToDomain(teamsSql), nil
}

func (s *TeamService) Update(ctx context.Context, id int32, upd TeamUpdate) error {
	name := ""
	if upd.Name != nil {
		name = *upd.Name
	}

	_, err := s.queries.TeamUpdate(ctx, queries.TeamUpdateParams{
		ID:   id,
		Name: name,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTeamNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrTeamNameExists
		}
		return err
	}

	return nil
}

func (s *TeamService) Delete(ctx context.Context, id int32) error {
	rows, err := s.queries.TeamDelete(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrTeamNotFound
	}

	return nil
}

func (s *TeamService) teamsSqlToDomain(teamsSql []queries.TTeam) []domain.Team {
	teams := make([]domain.Team, len(teamsSql))

	for i, r := range teamsSql {
		teams[i] = s.teamSqlToDomain(&r)
	}

	return teams
}

func (s *TeamService) teamSqlToDomain(teamSql *queries.TTeam) domain.Team {
	return domain.Team{
		ID:   teamSql.ID,
		Name: teamSql.Name,
	}
}
