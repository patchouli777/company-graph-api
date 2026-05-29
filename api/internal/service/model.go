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
