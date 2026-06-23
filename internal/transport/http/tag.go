package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"tr-api/internal/domain"
	"tr-api/internal/service"
	"tr-api/pkg/api"

	"github.com/ggicci/httpin"
)

type EmployeeTagService interface {
	Get(ctx context.Context, id int32) (*domain.EmployeeTag, error)
	Create(ctx context.Context, cr service.EmployeeTagCreate) error
	List(ctx context.Context, f service.EmployeeTagFilter) ([]domain.EmployeeTag, error)
	Update(ctx context.Context, id int32, upd service.EmployeeTagUpdate) error
	Delete(ctx context.Context, id int32) error
}

func NewEmployeeTagHandler(s EmployeeTagService) *EmployeeTagHandler {
	return &EmployeeTagHandler{service: s}
}

type EmployeeTagHandler struct {
	service EmployeeTagService
}

// Get retrieves an employee tag by ID
//
//	@Summary		Get an employee tag by ID
//	@Description	Retrieve employee tag details by providing the employee tag ID
//	@Tags			employee-tags
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int						true	"Employee Tag ID"
//	@Success		200	{object}	api.EmployeeTagResponse	"Employee tag found"
//	@Failure		400	{object}	api.ErrorResponse		"Invalid employee tag ID"
//	@Failure		404	{object}	api.ErrorResponse		"Employee tag not found"
//	@Failure		500	{object}	api.ErrorResponse		"Internal server error"
//	@Router			/employee-tags/{id} [get]
func (eth *EmployeeTagHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgEmployeeTagIdError)
		return
	}

	employeeTag, err := eth.service.Get(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrEmployeeTagNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusOK, employeeTagToResponse(employeeTag))
}

// List lists employee tags with pagination.
//
//	@Summary		List employee tags
//	@Description	Retrieve a paginated list of employee tags. Supports pagination via query parameters per_page and page.
//	@Tags			employee-tags
//	@Accept			json
//	@Produce		json
//	@Param			per_page	query		int32	false	"Number of items per page (default: 20)"
//	@Param			page		query		int32	false	"Page number (default: 1)"
//	@Success		200			{object}	api.EmployeeTagListResponse
//	@Failure		500			{object}	api.ErrorResponse	"failed to list employee tags"
//	@Router			/employee-tags [get]
func (eth *EmployeeTagHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	qp := ctx.Value(httpin.Input).(*api.EmployeeTagListRequest)
	filter := service.EmployeeTagFilter{
		Offset: int(qp.PerPage * (qp.Page - 1)),
		Limit:  int(qp.PerPage),
	}
	employeeTags, err := eth.service.List(ctx, filter)
	if err != nil {
		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to list employee tags")
		return
	}

	response := employeeTagsToResponse(employeeTags)
	WriteResponse(ctx, w, http.StatusOK, response)
}

// Post creates a new employee tag
//
//	@Summary		Create a new employee tag
//	@Description	Create a new employee tag with the provided name
//	@Tags			employee-tags
//	@Accept			json
//	@Produce		json
//	@Param			employee-tag	body		api.EmployeeTagCreateRequest	true	"Employee tag creation data"
//	@Success		200				{object}	nil								"Employee tag created successfully"
//	@Failure		400				{object}	api.ErrorResponse				"Invalid JSON or missing required field (name)"
//	@Failure		409				{object}	api.ErrorResponse				"Employee tag name already exists"
//	@Failure		500				{object}	api.ErrorResponse				"Internal server error"
//	@Router			/employee-tags [post]
func (eth *EmployeeTagHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req api.EmployeeTagCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, ErrEmployeeTagNameRequired, http.StatusBadRequest, ErrEmployeeTagNameRequired.Error())
		return
	}

	err := eth.service.Create(ctx, service.EmployeeTagCreate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrEmployeeTagNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to create employee tag")
		return
	}

	WriteResponse(ctx, w, http.StatusOK, nil)
}

// Patch updates an existing employee tag partially
//
//	@Summary		Update an employee tag partially
//	@Description	Update employee tag name by ID. At least the name field must be provided
//	@Tags			employee-tags
//	@Accept			json
//	@Produce		json
//	@Param			id				path		int								true	"Employee Tag ID"
//	@Param			employee-tag	body		api.EmployeeTagUpdateRequest	true	"Employee tag update data (name)"
//	@Success		204				{object}	nil								"Employee tag updated successfully"
//	@Failure		400				{object}	api.ErrorResponse				"Invalid ID or no fields to update"
//	@Failure		404				{object}	api.ErrorResponse				"Employee tag not found"
//	@Failure		409				{object}	api.ErrorResponse				"Employee tag name already exists"
//	@Failure		500				{object}	api.ErrorResponse				"Internal server error"
//	@Router			/employee-tags/{id} [patch]
func (eth *EmployeeTagHandler) Patch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgEmployeeTagIdError)
		return
	}

	var req api.EmployeeTagUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == nil {
		WriteError(ctx, w, errors.New("no fields to update"), http.StatusBadRequest, "at least one field (name) must be provided")
		return
	}

	err = eth.service.Update(ctx, int32(id), service.EmployeeTagUpdate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrEmployeeTagNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, service.ErrEmployeeTagNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

// Delete removes an employee tag by ID
//
//	@Summary		Delete an employee tag
//	@Description	Remove an employee tag by providing the employee tag ID
//	@Tags			employee-tags
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int					true	"Employee Tag ID"
//	@Success		204	{object}	nil					"Employee tag deleted successfully"
//	@Failure		400	{object}	api.ErrorResponse	"Invalid employee tag ID"
//	@Failure		404	{object}	api.ErrorResponse	"Employee tag not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/employee-tags/{id} [delete]
func (eth *EmployeeTagHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgEmployeeTagIdError)
		return
	}

	err = eth.service.Delete(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrEmployeeTagNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

func employeeTagToResponse(et *domain.EmployeeTag) api.EmployeeTagResponse {
	return api.EmployeeTagResponse{
		ID:   et.ID,
		Name: et.Name,
	}
}

func employeeTagsToResponse(employeeTags []domain.EmployeeTag) []api.EmployeeTagResponse {
	response := make([]api.EmployeeTagResponse, len(employeeTags))

	for i, et := range employeeTags {
		response[i] = employeeTagToResponse(&et)
	}

	return response
}
