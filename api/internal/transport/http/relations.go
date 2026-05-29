package controller

import (
	"net/http"
)

func NewRelationsHandler() *RelationsHandler {
	return &RelationsHandler{}
}

type RelationsHandler struct{}

func (eh *RelationsHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	WriteError(ctx, w, ErrNotImplemented, http.StatusBadRequest, ErrNotImplemented.Error())
}
