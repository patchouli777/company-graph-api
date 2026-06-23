package api

type EmployeeTagListRequest struct {
	ListFilter
}

type EmployeeTagCreateRequest struct {
	Name string `json:"name"`
}

type EmployeeTagUpdateRequest struct {
	Name *string `json:"name,omitempty"`
}

type EmployeeTagResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type EmployeeTagListResponse = []EmployeeTagResponse
