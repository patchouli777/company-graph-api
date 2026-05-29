package controller

import (
	"net/http"
)

func NewRolesHandler() *RolesHandler {
	return &RolesHandler{}
}

type RolesHandler struct{}

func (eh *RolesHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	WriteError(ctx, w, ErrNotImplemented, http.StatusBadRequest, ErrNotImplemented.Error())
}
