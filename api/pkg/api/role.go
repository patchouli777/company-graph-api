package api

type RoleListRequest struct {
	ListFilter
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

type RoleListResponse = []RoleResponse
