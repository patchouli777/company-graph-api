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

type RoleService interface {
	Get(ctx context.Context, id int32) (*domain.Role, error)
	Create(ctx context.Context, cr service.RoleCreate) error
	List(ctx context.Context, f service.RoleFilter) ([]domain.Role, error)
	Update(ctx context.Context, id int32, upd service.RoleUpdate) error
	Delete(ctx context.Context, id int32) error
}

func NewRolesHandler(s RoleService) *RolesHandler {
	return &RolesHandler{service: s}
}

type RolesHandler struct {
	service RoleService
}

// Get retrieves a role by ID
//
//	@Summary		Get a role by ID
//	@Description	Retrieve role details by providing the role ID
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int					true	"Role ID"
//	@Success		200	{object}	api.RoleResponse	"Role found"
//	@Failure		400	{object}	api.ErrorResponse	"Invalid role ID"
//	@Failure		404	{object}	api.ErrorResponse	"Role not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/roles/{id} [get]
func (rh *RolesHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgRoleIdError)
		return
	}

	role, err := rh.service.Get(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrRoleNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusOK, roleToResponse(role))
}

// List retrieves all roles with filtering options
//
//	@Summary		List all roles
//	@Description	Retrieve a list of roles with optional limit and offset filtering
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Param			limit	query		int					false	"Maximum number of results (1-1000)"	default(100)
//	@Param			offset	query		int					false	"Number of results to skip"				default(0)
//	@Success		200		{array}		api.RoleResponse	"List of roles"
//	@Failure		400		{object}	api.ErrorResponse	"Invalid limit or offset parameter"
//	@Failure		500		{object}	api.ErrorResponse	"Internal server error"
//	@Router			/roles [get]
func (rh *RolesHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	filter := service.RoleFilter{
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

	roles, err := rh.service.List(ctx, filter)
	if err != nil {
		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to list roles")
		return
	}

	response := rolesToResponse(roles)
	WriteResponse(ctx, w, http.StatusOK, response)
}

// Post creates a new role
//
//	@Summary		Create a new role
//	@Description	Create a new role with the provided name
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Param			role	body		api.RoleCreateRequest	true	"Role creation data"
//	@Success		200		{object}	nil						"Role created successfully"
//	@Failure		400		{object}	api.ErrorResponse		"Invalid JSON or missing required field (name)"
//	@Failure		409		{object}	api.ErrorResponse		"Role name already exists"
//	@Failure		500		{object}	api.ErrorResponse		"Internal server error"
//	@Router			/roles [post]
func (rh *RolesHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req api.RoleCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, ErrRoleNameRequired, http.StatusBadRequest, ErrRoleNameRequired.Error())
		return
	}

	err := rh.service.Create(ctx, service.RoleCreate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrRoleNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to create role")
		return
	}

	WriteResponse(ctx, w, http.StatusOK, nil)
}

// Patch updates an existing role partially
//
//	@Summary		Update a role partially
//	@Description	Update role name by ID. At least the name field must be provided
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"Role ID"
//	@Param			role	body		api.RoleUpdateRequest	true	"Role update data (name)"
//	@Success		204		{object}	nil						"Role updated successfully"
//	@Failure		400		{object}	api.ErrorResponse		"Invalid ID or no fields to update"
//	@Failure		404		{object}	api.ErrorResponse		"Role not found"
//	@Failure		409		{object}	api.ErrorResponse		"Role name already exists"
//	@Failure		500		{object}	api.ErrorResponse		"Internal server error"
//	@Router			/roles/{id} [patch]
func (rh *RolesHandler) Patch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgRoleIdError)
		return
	}

	var req api.RoleUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == nil {
		WriteError(ctx, w, errors.New("no fields to update"), http.StatusBadRequest, "at least one field (name) must be provided")
		return
	}

	err = rh.service.Update(ctx, int32(id), service.RoleUpdate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrRoleNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, service.ErrRoleNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

// Delete removes a role by ID
//
//	@Summary		Delete a role
//	@Description	Remove a role by providing the role ID
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int					true	"Role ID"
//	@Success		204	{object}	nil					"Role deleted successfully"
//	@Failure		400	{object}	api.ErrorResponse	"Invalid role ID"
//	@Failure		404	{object}	api.ErrorResponse	"Role not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/roles/{id} [delete]
func (rh *RolesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgRoleIdError)
		return
	}

	err = rh.service.Delete(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrRoleNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

func roleToResponse(role *domain.Role) api.RoleResponse {
	return api.RoleResponse{
		ID:        role.ID,
		Name:      role.Name,
		CreatedAt: role.CreatedAt.Format(time.RFC3339),
		UpdatedAt: role.UpdatedAt.Format(time.RFC3339),
	}
}

func rolesToResponse(roles []domain.Role) []api.RoleResponse {
	response := make([]api.RoleResponse, len(roles))

	for i, r := range roles {
		response[i] = roleToResponse(&r)
	}

	return response
}
