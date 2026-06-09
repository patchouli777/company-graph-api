package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
	"tr-api/internal/domain"
	"tr-api/internal/service"
	"tr-api/pkg/api"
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

// Get retrieves a relation by ID
//
//	@Summary		Get a relation by ID
//	@Description	Retrieve relation details by providing the relation ID
//	@Tags			relations
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int						true	"Relation ID"
//	@Success		200	{object}	api.RelationResponse	"Relation found"
//	@Failure		400	{object}	api.ErrorResponse		"Invalid relation ID"
//	@Failure		404	{object}	api.ErrorResponse		"Relation not found"
//	@Failure		500	{object}	api.ErrorResponse		"Internal server error"
//	@Router			/relations/{id} [get]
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

// List retrieves all relations with filtering options
//
//	@Summary		List all relations
//	@Description	Retrieve a list of relations with optional limit and offset filtering
//	@Tags			relations
//	@Accept			json
//	@Produce		json
//	@Param			limit	query		int						false	"Maximum number of results (1-1000)"	default(100)
//	@Param			offset	query		int						false	"Number of results to skip"				default(0)
//	@Success		200		{array}		api.RelationResponse	"List of relations"
//	@Failure		400		{object}	api.ErrorResponse		"Invalid limit or offset parameter"
//	@Failure		500		{object}	api.ErrorResponse		"Internal server error"
//	@Router			/relations [get]
func (rlh *RelationsHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	filter := service.RelationFilter{
		Limit:  100,
		Offset: 0,
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.ParseInt(limitStr, 10, 32)
		if err != nil || limit <= 0 || limit > 1000 {
			WriteError(ctx, w, errors.New("invalid limit"), http.StatusBadRequest, "limit must be a positive integer between 1 and 1000")
			return
		}
		filter.Limit = int(limit)
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		offset, err := strconv.ParseInt(offsetStr, 10, 32)
		if err != nil || offset < 0 {
			WriteError(ctx, w, errors.New("invalid offset"), http.StatusBadRequest, "offset must be a non-negative integer")
			return
		}
		filter.Offset = int(offset)
	}

	relations, err := rlh.service.List(ctx, filter)
	if err != nil {
		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to list roles")
		return
	}

	response := relationsToResponse(relations)
	WriteResponse(ctx, w, http.StatusOK, response)
}

// Post creates a new relation
//
//	@Summary		Create a new relation
//	@Description	Create a new relation with the provided name
//	@Tags			relations
//	@Accept			json
//	@Produce		json
//	@Param			relation	body		api.RelationCreateRequest	true	"Relation creation data"
//	@Success		200			{object}	nil							"Relation created successfully"
//	@Failure		400			{object}	api.ErrorResponse			"Invalid JSON or missing required field (name)"
//	@Failure		409			{object}	api.ErrorResponse			"Relation name already exists"
//	@Failure		500			{object}	api.ErrorResponse			"Internal server error"
//	@Router			/relations [post]
func (rlh *RelationsHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req api.RelationCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, ErrRelationNameRequired, http.StatusBadRequest, ErrRelationNameRequired.Error())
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

// Patch updates an existing relation partially
//
//	@Summary		Update a relation partially
//	@Description	Update relation name by ID. At least the name field must be provided
//	@Tags			relations
//	@Accept			json
//	@Produce		json
//	@Param			id			path		int							true	"Relation ID"
//	@Param			relation	body		api.RelationUpdateRequest	true	"Relation update data (name)"
//	@Success		204			{object}	nil							"Relation updated successfully"
//	@Failure		400			{object}	api.ErrorResponse			"Invalid ID or no fields to update"
//	@Failure		404			{object}	api.ErrorResponse			"Relation not found"
//	@Failure		409			{object}	api.ErrorResponse			"Relation name already exists"
//	@Failure		500			{object}	api.ErrorResponse			"Internal server error"
//	@Router			/relations/{id} [patch]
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
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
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

// Delete removes a relation by ID
//
//	@Summary		Delete a relation
//	@Description	Remove a relation by providing the relation ID
//	@Tags			relations
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int					true	"Relation ID"
//	@Success		204	{object}	nil					"Relation deleted successfully"
//	@Failure		400	{object}	api.ErrorResponse	"Invalid relation ID"
//	@Failure		404	{object}	api.ErrorResponse	"Relation not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/relations/{id} [delete]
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

func relationsToResponse(relations []domain.Relation) []api.RelationResponse {
	response := make([]api.RelationResponse, len(relations))

	for i, r := range relations {
		response[i] = relationToResponse(&r)
	}

	return response
}
