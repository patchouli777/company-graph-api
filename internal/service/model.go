package service

type ListBaseFilter struct {
	Offset int
	Limit  int
}

type EmployeeCreate struct {
	Name         string
	Email        string
	IDMattermost string
}

type EmployeeUpdate struct {
	Name         *string
	Email        *string
	IDMattermost *string
}

type EmployeeFilter struct {
	Include []string
}

type EmployeesFilter struct {
	Include []string
	Offset  int
	Limit   int
}

type ProjectCreate struct {
	Name string
}

type ProjectUpdate struct {
	Name *string
}

type ProjectFilter struct {
	Include []string
}

type ProjectsFilter struct {
	Include []string
	Offset  int
	Limit   int
}

type RoleCreate struct {
	Name string
}

type RoleUpdate struct {
	Name *string
}

type RoleFilter struct {
	Offset int
	Limit  int
}

type RelationCreate struct {
	Name string
}

type RelationUpdate struct {
	Name *string
}

type RelationFilter struct {
	Offset int
	Limit  int
}
type EmployeeTagCreate struct {
	Name string
}

type EmployeeTagUpdate struct {
	Name *string
}

type EmployeeTagFilter struct {
	Offset int
	Limit  int
}
type TeamCreate struct {
	Name string
}

type TeamUpdate struct {
	Name *string
}

type TeamFilter struct {
	Offset int
	Limit  int
}
