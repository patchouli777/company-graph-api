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

type ProjectService interface {
	Get(ctx context.Context, id int32) (*domain.Project, error)
	GetWithEmployees(ctx context.Context, id int32) (*domain.ProjectWithEmployees, error)
	Create(ctx context.Context, cr service.ProjectCreate) error
	List(ctx context.Context, f service.ProjectFilter) ([]domain.Project, error)
	Update(ctx context.Context, id int32, upd service.ProjectUpdate) error
	Delete(ctx context.Context, id int32) error
}

func NewProjectsHandler(s ProjectService) *ProjectsHandler {
	return &ProjectsHandler{service: s}
}

type ProjectsHandler struct {
	service ProjectService
}

// Get retrieves a project by ID with its employees
//
//	@Summary		Get a project by ID with employees
//	@Description	Retrieve project details including associated employees by providing the project ID
//	@Tags			projects
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int					true	"Project ID"
//	@Success		200	{object}	api.ProjectResponse	"Project found with employees"
//	@Failure		400	{object}	api.ErrorResponse	"Invalid project ID"
//	@Failure		404	{object}	api.ErrorResponse	"Project not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/projects/{id} [get]
func (ph *ProjectsHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgProjectIdError)
		return
	}

	project, err := ph.service.GetWithEmployees(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusOK, projectToResponse(project))
}

// List retrieves all projects (not implemented)
//
//	@Summary		List all projects
//	@Description	Retrieve a list of all projects - currently not implemented
//	@Tags			projects
//	@Accept			json
//	@Produce		json
//	@Failure		400	{object}	api.ErrorResponse	"Endpoint not implemented"
//	@Router			/projects [get]
func (ph *ProjectsHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	WriteError(ctx, w, ErrNotImplemented, http.StatusBadRequest, ErrNotImplemented.Error())
}

// Post creates a new project
//
//	@Summary		Create a new project
//	@Description	Create a new project with the provided name
//	@Tags			projects
//	@Accept			json
//	@Produce		json
//	@Param			project	body		api.ProjectCreateRequest	true	"Project creation data"
//	@Success		200		{object}	nil							"Project created successfully"
//	@Failure		400		{object}	api.ErrorResponse			"Invalid JSON or missing required field (name)"
//	@Failure		409		{object}	api.ErrorResponse			"Project name already exists"
//	@Failure		500		{object}	api.ErrorResponse			"Internal server error"
//	@Router			/projects [post]
func (ph *ProjectsHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req api.ProjectCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, ErrProjectNameRequired, http.StatusBadRequest, ErrProjectNameRequired.Error())
		return
	}

	err := ph.service.Create(ctx, service.ProjectCreate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrProjectNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to create project")
		return
	}

	WriteResponse(ctx, w, http.StatusOK, nil)
}

// Patch updates an existing project partially
//
//	@Summary		Update a project partially
//	@Description	Update project name by ID. At least the name field must be provided
//	@Tags			projects
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"Project ID"
//	@Param			project	body		api.ProjectUpdateRequest	true	"Project update data (name)"
//	@Success		204		{object}	nil							"Project updated successfully"
//	@Failure		400		{object}	api.ErrorResponse			"Invalid ID or no fields to update"
//	@Failure		404		{object}	api.ErrorResponse			"Project not found"
//	@Failure		409		{object}	api.ErrorResponse			"Project name already exists"
//	@Failure		500		{object}	api.ErrorResponse			"Internal server error"
//	@Router			/projects/{id} [patch]
func (ph *ProjectsHandler) Patch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgProjectIdError)
		return
	}

	var req api.ProjectUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == nil {
		WriteError(ctx, w, errors.New("no fields to update"), http.StatusBadRequest, "at least one field (name) must be provided")
		return
	}

	err = ph.service.Update(ctx, int32(id), service.ProjectUpdate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, service.ErrProjectNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

// Delete removes a project by ID
//
//	@Summary		Delete a project
//	@Description	Remove a project by providing the project ID
//	@Tags			projects
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int					true	"Project ID"
//	@Success		204	{object}	nil					"Project deleted successfully"
//	@Failure		400	{object}	api.ErrorResponse	"Invalid project ID"
//	@Failure		404	{object}	api.ErrorResponse	"Project not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/projects/{id} [delete]
func (ph *ProjectsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgProjectIdError)
		return
	}

	err = ph.service.Delete(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

func projectToResponse(proj *domain.ProjectWithEmployees) api.ProjectResponse {
	employees := make([]api.ProjectResponseEmployee, len(proj.Employees))
	for i, e := range proj.Employees {
		employees[i] = api.ProjectResponseEmployee{
			Id:           e.ID,
			Name:         e.Name,
			IdMattermost: e.IDMattermost,
			Role:         e.Role,
			Email:        e.Email,
		}
	}

	var startedAt *string = nil
	var endedAt *string = nil

	if proj.StartedAt.Valid {
		temp := proj.StartedAt.Time.String()
		startedAt = &temp
	}

	if proj.EndedAt.Valid {
		temp := proj.EndedAt.Time.String()
		endedAt = &temp
	}

	return api.ProjectResponse{
		ID:        proj.ID,
		Name:      proj.Name,
		StartedAt: startedAt,
		EndedAt:   endedAt,
		Employees: employees,
		CreatedAt: proj.CreatedAt.Format(time.RFC3339),
		UpdatedAt: proj.UpdatedAt.Format(time.RFC3339),
	}
}
