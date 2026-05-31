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

type EmployeeFilter struct{}

type ProjectCreate struct {
	Name string
}

type ProjectUpdate struct {
	Name *string
}

type ProjectFilter struct{}

type RoleCreate struct {
	Name string
}

type RoleUpdate struct {
	Name *string
}

type RoleFilter struct{}

type RelationCreate struct {
	Name string
}

type RelationUpdate struct {
	Name *string
}

type RelationFilter struct{}
