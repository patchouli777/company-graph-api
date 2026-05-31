package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"tr-api/internal/domain"
	"tr-api/internal/service"
	"tr-api/pkg/api"
	"strconv"
	"time"
)

type RelationService interface {
	Get(ctx context.Context, id int32) (*domain.Relation, error)
	Create(ctx context.Context, cr service.RelationCreate) error
	List(ctx context.Context, f service.RelationFilter) ([]domain.Relation, error)
	Update(ctx context.Context, id int32, upd service.RelationUpdate) error
	Delete(ctx context.Context, id int32) error
}

func NewRelationsHandler(s RelationService) *RelationsHandler {
	return &RelationsHandler{service: s}
}

type RelationsHandler struct {
	service RelationService
}

func (rlh *RelationsHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgRelationIdError)
		return
	}

	relation, err := rlh.service.Get(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrRelationNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusOK, relationToResponse(relation))
}

func (rlh *RelationsHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	WriteError(ctx, w, ErrNotImplemented, http.StatusBadRequest, ErrNotImplemented.Error())
}

func (rlh *RelationsHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req api.RelationCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, errors.New("invalid JSON"), http.StatusBadRequest, "failed to parse request body")
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, errors.New("name is required"), http.StatusBadRequest, "name is required")
		return
	}

	err := rlh.service.Create(ctx, service.RelationCreate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrRelationNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to create relation")
		return
	}

	WriteResponse(ctx, w, http.StatusOK, nil)
}

func (rlh *RelationsHandler) Patch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgRelationIdError)
		return
	}

	var req api.RelationUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, errors.New("invalid JSON"), http.StatusBadRequest, "failed to parse request body")
		return
	}
	defer r.Body.Close()

	if req.Name == nil {
		WriteError(ctx, w, errors.New("no fields to update"), http.StatusBadRequest, "at least one field (name) must be provided")
		return
	}

	err = rlh.service.Update(ctx, int32(id), service.RelationUpdate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrRelationNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, service.ErrRelationNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

func (rlh *RelationsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgRelationIdError)
		return
	}

	err = rlh.service.Delete(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrRelationNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

func relationToResponse(rel *domain.Relation) api.RelationResponse {
	return api.RelationResponse{
		ID:        rel.ID,
		Name:      rel.Name,
		CreatedAt: rel.CreatedAt.Format(time.RFC3339),
		UpdatedAt: rel.UpdatedAt.Format(time.RFC3339),
	}
}
