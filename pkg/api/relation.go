package api

type RelationListRequest struct {
	ListFilter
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

type RelationListResponse = []RelationResponse
