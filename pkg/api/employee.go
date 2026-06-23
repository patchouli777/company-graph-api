package api

type EmployeeCreateRequest struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	IDMattermost string `json:"id_mattermost"`
}

type EmployeeUpdateRequest struct {
	Name         *string `json:"name,omitempty"`
	Email        *string `json:"email,omitempty"`
	IDMattermost *string `json:"id_mattermost,omitempty"`
}

type EmployeeResponse struct {
	ID           int32             `json:"id"`
	Name         string            `json:"name"`
	Email        string            `json:"email"`
	IDMattermost string            `json:"id_mattermost"`
	CreatedAt    string            `json:"created_at"`
	UpdatedAt    string            `json:"updated_at"`
	Projects     []ProjectResponse `json:"projects"`
}

type EmployeeListRequest struct {
	Include []string `in:"query=include"`
	ListFilter
}

type EmployeeGetRequest struct {
	Include []string `in:"query=include"`
}
