package controller

import (
	"net/http"
)

func NewProjectsHandler() *ProjectsHandler {
	return &ProjectsHandler{}
}

type ProjectsHandler struct{}

func (eh *ProjectsHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	WriteError(ctx, w, ErrNotImplemented, http.StatusBadRequest, ErrNotImplemented.Error())
}
