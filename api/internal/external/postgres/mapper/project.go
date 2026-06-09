package mapper

import (
	"encoding/json"
	"tr-api/internal/domain"
	"tr-api/internal/external/postgres/queries"
)

func EmployeesSqlToDomain(employeesSql []queries.EmployeeSelectManyWithProjectsRow) ([]domain.Employee, error) {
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

func EmployeeSqlToDomain(employeeSql *queries.EmployeeSelectFullRow) (*domain.Employee, error) {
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
