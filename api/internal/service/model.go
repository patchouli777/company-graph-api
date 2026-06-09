package service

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
	Offset int
	Limit  int
}

type ProjectCreate struct {
	Name string
}

type ProjectUpdate struct {
	Name *string
}

type ProjectFilter struct {
	Offset int
	Limit  int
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
