package api

type ErrorResponse struct {
	Success bool              `json:"success"`
	Errors  map[string]string `json:"errors"`
}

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

type EmployeeFilterRequest struct {
	Limit  int32 `json:"limit"`
	Offset int32 `json:"offset"`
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

type RoleCreateRequest struct {
	Name string `json:"name"`
}

type RoleUpdateRequest struct {
	Name *string `json:"name,omitempty"`
}

type RoleResponse struct {
	ID        int32  `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type RelationCreateRequest struct {
	Name string `json:"name"`
}

type RelationUpdateRequest struct {
	Name *string `json:"name,omitempty"`
}

type RelationResponse struct {
	ID        int32  `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
