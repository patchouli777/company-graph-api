package mapper

import (
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"
)

func RelationsSqlToDomain(relationsSql []queries.TRelation) []domain.Relation {
	relations := make([]domain.Relation, len(relationsSql))

	for i, r := range relationsSql {
		relations[i] = RelationSqlToDomain(&r)
	}

	return relations
}

func RelationSqlToDomain(relationSql *queries.TRelation) domain.Relation {
	return domain.Relation{
		ID:   relationSql.ID,
		Name: relationSql.Name,
	}
}
