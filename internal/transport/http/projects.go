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

	"github.com/ggicci/httpin"
)

type ProjectService interface {
	Get(ctx context.Context, id int32, params service.ProjectFilter) (*domain.Project, error)
	Create(ctx context.Context, cr service.ProjectCreate) error
	List(ctx context.Context, f service.ProjectsFilter) ([]domain.Project, error)
	Update(ctx context.Context, id int32, upd service.ProjectUpdate) error
	Delete(ctx context.Context, id int32) error
}

func NewProjectsHandler(s ProjectService) *ProjectsHandler {
	return &ProjectsHandler{service: s}
}

type ProjectsHandler struct {
	service ProjectService
}

// Get gets a project by ID with optional inclusion of related data.
//
//	@Summary		Get a project
//	@Description	Retrieve a project by its ID. Optionally include related data using the include query parameter (e.g., include=employees).
//	@Tags			projects
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int32	true	"Project ID"
//	@Param			include	query		string	false	"Optional related data to include (employees)"
//	@Success		200		{object}	api.ProjectResponse
//	@Failure		400		{object}	api.ErrorResponse	"MsgProjectIdError"
//	@Failure		404		{object}	api.ErrorResponse	"Project not found"
//	@Failure		500		{object}	api.ErrorResponse	"MsgInternalServerError"
//	@Router			/projects/{id} [get]
func (ph *ProjectsHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgProjectIdError)
		return
	}

	input := ctx.Value(httpin.Input).(*api.ProjectGetRequest)
	project, err := ph.service.Get(ctx, int32(id), service.ProjectFilter{Include: input.Include})
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	response := projectToResponse(project)
	WriteResponse(ctx, w, http.StatusOK, response)
}

// List lists projects with pagination and optional inclusion of related data.
//
//	@Summary		List projects
//	@Description	Retrieve a paginated list of projects. Supports pagination via query parameters per_page and page. The include query parameter can be used to optionally include related employees in the response (e.g., include=employees).
//	@Tags			projects
//	@Accept			json
//	@Produce		json
//	@Param			per_page	query		int32	false	"Number of items per page (default: 20)"
//	@Param			page		query		int32	false	"Page number (default: 1)"
//	@Param			include		query		string	false	"Optional related data to include (employees)."
//	@Success		200			{object}	api.ProjectListResponse
//	@Failure		500			{object}	api.ErrorResponse
//	@Router			/projects [get]
func (ph *ProjectsHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	qp := ctx.Value(httpin.Input).(*api.ProjectListRequest)
	filter := service.ProjectsFilter{
		Include: qp.Include,
		Offset:  int(qp.PerPage * (qp.Page - 1)),
		Limit:   int(qp.PerPage),
	}
	res, err := ph.service.List(ctx, filter)
	if err != nil {
		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	response := projectsToResponse(res)
	WriteResponse(ctx, w, http.StatusOK, response)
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

func projectToResponse(proj *domain.Project) api.ProjectResponse {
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

func projectsToResponse(projs []domain.Project) []api.ProjectResponse {
	response := make([]api.ProjectResponse, len(projs))

	for i, p := range projs {
		response[i] = projectToResponse(&p)
	}

	return response
}
