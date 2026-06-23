package api

type ProjectGetRequest struct {
	Include []string `in:"query=include"`
}

type ProjectListRequest struct {
	Include []string `in:"query=include"`
	ListFilter
}

type ProjectCreateRequest struct {
	Name string `json:"name"`
}

type ProjectUpdateRequest struct {
	Name *string `json:"name,omitempty"`
}

type ProjectResponseEmployee struct {
	Id           int32  `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	IdMattermost string `json:"id_mattermost"`
	Role         string `json:"role"`
}

type ProjectResponse struct {
	ID        int32                     `json:"id"`
	Name      string                    `json:"name"`
	StartedAt *string                   `json:"started_at"`
	EndedAt   *string                   `json:"ended_at"`
	CreatedAt string                    `json:"created_at"`
	UpdatedAt string                    `json:"updated_at"`
	Employees []ProjectResponseEmployee `json:"employees"`
}

type ProjectListResponse = []ProjectResponse
