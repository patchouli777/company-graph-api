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

type TeamService interface {
	Get(ctx context.Context, id int32) (*domain.Team, error)
	Create(ctx context.Context, cr service.TeamCreate) error
	List(ctx context.Context, f service.TeamFilter) ([]domain.Team, error)
	Update(ctx context.Context, id int32, upd service.TeamUpdate) error
	Delete(ctx context.Context, id int32) error
}

func NewTeamHandler(s TeamService) *TeamHandler {
	return &TeamHandler{service: s}
}

type TeamHandler struct {
	service TeamService
}

// Get retrieves a team by ID
//
//	@Summary		Get a team by ID
//	@Description	Retrieve team details by providing the team ID
//	@Tags			teams
//	@Param			id	path		int					true	"Team ID"
//	@Success		200	{object}	api.TeamResponse	"Team found"
//	@Failure		400	{object}	api.ErrorResponse	"Invalid team ID"
//	@Failure		404	{object}	api.ErrorResponse	"Team not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/teams/{id} [get]
func (th *TeamHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgTeamIdError)
		return
	}

	team, err := th.service.Get(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrTeamNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusOK, teamToResponse(team))
}

// List lists teams with pagination.
//
//	@Summary		List teams
//	@Description	Retrieve a paginated list of teams. Supports pagination via query parameters per_page and page.
//	@Tags			teams
//	@Accept			json
//	@Produce		json
//	@Param			per_page	query		int32	false	"Number of items per page (default: 20)"
//	@Param			page		query		int32	false	"Page number (default: 1)"
//	@Success		200			{object}	api.TeamListResponse
//	@Failure		500			{object}	api.ErrorResponse	"failed to list teams"
//	@Router			/teams [get]
func (th *TeamHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	qp := ctx.Value(httpin.Input).(*api.TeamListRequest)
	filter := service.TeamFilter{
		Offset: int(qp.PerPage * (qp.Page - 1)),
		Limit:  int(qp.PerPage),
	}
	teams, err := th.service.List(ctx, filter)
	if err != nil {
		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to list teams")
		return
	}

	response := teamsToResponse(teams)
	WriteResponse(ctx, w, http.StatusOK, response)
}

// Post creates a new team
//
//	@Summary		Create a new team
//	@Description	Create a new team with the provided name
//	@Tags			teams
//	@Accept			json
//	@Produce		json
//	@Param			team	body		api.TeamCreateRequest	true	"Team creation data"
//	@Success		200		{object}	nil						"Team created successfully"
//	@Failure		400		{object}	api.ErrorResponse		"Invalid JSON or missing required field (name)"
//	@Failure		409		{object}	api.ErrorResponse		"Team name already exists"
//	@Failure		500		{object}	api.ErrorResponse		"Internal server error"
//	@Router			/teams [post]
func (th *TeamHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req api.TeamCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, ErrTeamNameRequired, http.StatusBadRequest, ErrTeamNameRequired.Error())
		return
	}

	err := th.service.Create(ctx, service.TeamCreate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrTeamNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to create team")
		return
	}

	WriteResponse(ctx, w, http.StatusOK, nil)
}

// Patch updates an existing team partially
//
//	@Summary		Update a team partially
//	@Description	Update team name by ID. At least the name field must be provided
//	@Tags			teams
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"Team ID"
//	@Param			team	body		api.TeamUpdateRequest	true	"Team update data (name)"
//	@Success		204		{object}	nil						"Team updated successfully"
//	@Failure		400		{object}	api.ErrorResponse		"Invalid ID or no fields to update"
//	@Failure		404		{object}	api.ErrorResponse		"Team not found"
//	@Failure		409		{object}	api.ErrorResponse		"Team name already exists"
//	@Failure		500		{object}	api.ErrorResponse		"Internal server error"
//	@Router			/teams/{id} [patch]
func (th *TeamHandler) Patch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgTeamIdError)
		return
	}

	var req api.TeamUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == nil {
		WriteError(ctx, w, errors.New("no fields to update"), http.StatusBadRequest, "at least one field (name) must be provided")
		return
	}

	err = th.service.Update(ctx, int32(id), service.TeamUpdate{
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, service.ErrTeamNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, service.ErrTeamNameExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

// Delete removes a team by ID
//
//	@Summary		Delete a team
//	@Description	Remove a team by providing the team ID
//	@Tags			teams
//	@Accept			json
//	@Produce		json
//	@Failure		400	{object}	api.ErrorResponse	"Invalid team ID"
//	@Failure		404	{object}	api.ErrorResponse	"Team not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/teams/{id} [delete]
func (th *TeamHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgTeamIdError)
		return
	}

	err = th.service.Delete(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrTeamNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

func teamToResponse(t *domain.Team) api.TeamResponse {
	return api.TeamResponse{
		ID:   t.ID,
		Name: t.Name,
	}
}

func teamsToResponse(teams []domain.Team) []api.TeamResponse {
	response := make([]api.TeamResponse, len(teams))

	for i, t := range teams {
		response[i] = teamToResponse(&t)
	}

	return response
}
