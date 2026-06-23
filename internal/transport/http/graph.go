package controller

import (
	"context"
	"errors"
	"net/http"
	"tr-api/internal/domain"
)

type GraphService interface {
	Get(ctx context.Context, id int32) (*domain.Relation, error)
}

func NewGraphHandler(s GraphService) *GraphHandler {
	return &GraphHandler{service: s}
}

type GraphHandler struct {
	service GraphService
}

// {
// 	project: .wrk,
// 	employees: [
// 		{
// 			id: 1,
// 			name: asd,
// 			works_on: [1, 2, 3]
// 		},
// 		{
// 			id: 2,
// 			name: qwe,
// 			works_on: [4]
// 		},
// 	],
// 	relations: [
// 		{
// 			from: 1,
// 			to: 2,
// 			name: relation1,
// 			start_date: ...,
// 			end_date: ...,
// 		},
// 		{
// 			from: 1,
// 			to: 2,
// 			name: relation2,
// 			start_date: ...,
// 			end_date: ...,
// 		},
// 	],
// 	projects: [
// 		{
// 			id: 1,

// 		}
// 	]
// }

func (gh *GraphHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	WriteError(ctx, w, errors.New("not implemented"), http.StatusInternalServerError, "not implemented")
}
