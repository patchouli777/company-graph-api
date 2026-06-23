package controller

import (
	"net/http"
)

func NewAnnounceHandler() *AnnounceHandler {
	return &AnnounceHandler{}
}

type AnnounceHandler struct{}

func (ah *AnnounceHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	WriteError(ctx, w, ErrNotImplemented, http.StatusBadRequest, ErrNotImplemented.Error())
}
