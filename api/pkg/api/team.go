package api

type TeamListRequest struct {
	ListFilter
}

type TeamCreateRequest struct {
	Name string `json:"name"`
}

type TeamUpdateRequest struct {
	Name *string `json:"name,omitempty"`
}

type TeamResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type TeamListResponse = []TeamResponse
