package mapper

import (
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"
)

func RolesSqlToDomain(rolesSql []queries.TRole) []domain.Role {
	roles := make([]domain.Role, len(rolesSql))

	for i, r := range rolesSql {
		roles[i] = RoleSqlToDomain(&r)
	}

	return roles
}

func RoleSqlToDomain(roleSql *queries.TRole) domain.Role {
	return domain.Role{
		ID:   roleSql.ID,
		Name: roleSql.Name,
	}
}
