package api

type ListFilter struct {
	PerPage int32 `in:"query=per_page;default=20"`
	Page    int32 `in:"query=page;default=1"`
}

type ErrorResponse struct {
	Success bool              `json:"success"`
	Errors  map[string]string `json:"errors"`
}
