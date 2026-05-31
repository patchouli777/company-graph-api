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

type ProjectService interface {
	Get(ctx context.Context, id int32) (*domain.Project, error)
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

func (ph *ProjectsHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgProjectIdError)
		return
	}

	project, err := ph.service.Get(ctx, int32(id))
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

func (ph *ProjectsHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	WriteError(ctx, w, ErrNotImplemented, http.StatusBadRequest, ErrNotImplemented.Error())
}

func (ph *ProjectsHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req api.ProjectCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, errors.New("invalid JSON"), http.StatusBadRequest, "failed to parse request body")
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, errors.New("name is required"), http.StatusBadRequest, "name is required")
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
		WriteError(ctx, w, errors.New("invalid JSON"), http.StatusBadRequest, "failed to parse request body")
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
	return api.ProjectResponse{
		ID:        proj.ID,
		Name:      proj.Name,
		CreatedAt: proj.CreatedAt.Format(time.RFC3339),
		UpdatedAt: proj.UpdatedAt.Format(time.RFC3339),
	}
}
