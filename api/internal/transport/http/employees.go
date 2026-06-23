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

type EmployeeService interface {
	Get(ctx context.Context, id int32, f service.EmployeeFilter) (*domain.Employee, error)
	List(ctx context.Context, f service.EmployeesFilter) ([]domain.Employee, error)
	Create(ctx context.Context, cr service.EmployeeCreate) error
	Update(ctx context.Context, id int32, upd service.EmployeeUpdate) error
	Delete(ctx context.Context, id int32) error
}

func NewEmployeesHandler(s EmployeeService) *EmployeesHandler {
	return &EmployeesHandler{service: s}
}

type EmployeesHandler struct {
	service EmployeeService
}

// Get retrieves an employee by ID
//
//	@Summary		Get an employee by ID
//	@Description	Retrieve employee details by providing the employee ID
//	@Tags			employees
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"Employee ID"
//	@Param			include	query		[]string				false	"Include related data"	collectionFormat(multi)
//	@Success		200		{object}	api.EmployeeResponse	"Employee found"
//	@Failure		400		{object}	api.ErrorResponse		"Invalid employee ID"
//	@Failure		404		{object}	api.ErrorResponse		"Employee not found"
//	@Failure		500		{object}	api.ErrorResponse		"Internal server error"
//	@Router			/employees/{id} [get]
func (eh *EmployeesHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgEmployeeIdError)
		return
	}

	input := ctx.Value(httpin.Input).(*api.EmployeeGetRequest)
	employee, err := eh.service.Get(ctx, int32(id), service.EmployeeFilter{Include: input.Include})
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusOK, employeeToResponse(employee))
}

// List retrieves employees with pagination and optional includes
//
//	@Summary		List employees
//	@Description	Retrieve a paginated list of employees with optional related data includes
//	@Tags			employees
//	@Accept			json
//	@Produce		json
//	@Param			include		query		[]string				false	"Include related data. Allowed value: projects"	collectionFormat(multi)
//	@Param			page		query		int						false	"Page number"									default(1)		minimum(1)
//	@Param			per_page	query		int						false	"Items per page"								default(100)	minimum(1)
//	@Success		200			{array}		api.EmployeeResponse	"Employees found"
//	@Failure		500			{object}	api.ErrorResponse		"Internal server error"
//	@Router			/employees [get]
func (eh *EmployeesHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	qp := ctx.Value(httpin.Input).(*api.EmployeeListRequest)
	filter := service.EmployeesFilter{
		Include: qp.Include,
		Offset:  int(qp.PerPage * (qp.Page - 1)),
		Limit:   int(qp.PerPage),
	}
	employees, err := eh.service.List(ctx, filter)
	if err != nil {
		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to list employees")
		return
	}

	response := employeesToResponse(employees)
	WriteResponse(ctx, w, http.StatusOK, response)
}

// Post creates a new employee
//
//	@Summary		Create a new employee
//	@Description	Create a new employee with name, email, and optional Mattermost ID
//	@Tags			employees
//	@Accept			json
//	@Produce		json
//	@Param			employee	body		api.EmployeeCreateRequest	true	"Employee creation data"
//	@Success		200			{object}	nil							"Employee created successfully"
//	@Failure		400			{object}	api.ErrorResponse			"Invalid JSON or missing required fields (name, email)"
//	@Failure		409			{object}	api.ErrorResponse			"Email already exists"
//	@Failure		500			{object}	api.ErrorResponse			"Internal server error"
//	@Router			/employees [post]
func (eh *EmployeesHandler) Post(w http.ResponseWriter, r *http.Request) {
	// TODO: add go-validator
	ctx := r.Context()

	var req api.EmployeeCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, ErrEmployeeNameRequired, http.StatusBadRequest, ErrEmployeeNameRequired.Error())
		return
	}

	if req.Email == "" {
		WriteError(ctx, w, ErrEmployeeEmailRequired, http.StatusBadRequest, ErrEmployeeEmailRequired.Error())
		return
	}

	err := eh.service.Create(ctx, service.EmployeeCreate{
		Name:         req.Name,
		Email:        req.Email,
		IDMattermost: req.IDMattermost,
	})
	if err != nil {
		if errors.Is(err, service.ErrEmployeeEmailExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to create employee")
		return
	}

	WriteResponse(ctx, w, http.StatusOK, nil)
}

// Patch updates an existing employee partially
//
//	@Summary		Update an employee partially
//	@Description	Update employee details (name, email, or Mattermost ID) by ID. At least one field must be provided
//	@Tags			employees
//	@Accept			json
//	@Produce		json
//	@Param			id			path		int							true	"Employee ID"
//	@Param			employee	body		api.EmployeeUpdateRequest	true	"Employee update data (name, email, or id_mattermost)"
//	@Success		204			{object}	nil							"Employee updated successfully"
//	@Failure		400			{object}	api.ErrorResponse			"Invalid ID or no fields to update"
//	@Failure		404			{object}	api.ErrorResponse			"Employee not found"
//	@Failure		409			{object}	api.ErrorResponse			"Email already exists"
//	@Failure		500			{object}	api.ErrorResponse			"Internal server error"
//	@Router			/employees/{id} [patch]
func (eh *EmployeesHandler) Patch(w http.ResponseWriter, r *http.Request) {
	// TODO: add explicit and implicit null differentiation
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgEmployeeIdError)
		return
	}

	// TODO: add exact reason?
	var req api.EmployeeUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, ErrInvalidJSON, http.StatusBadRequest, ErrInvalidJSON.Error())
		return
	}
	defer r.Body.Close()

	if req.Name == nil && req.Email == nil && req.IDMattermost == nil {
		WriteError(ctx, w, errors.New("no fields to update"), http.StatusBadRequest, "at least one field (name, email, or id_mattermost) must be provided")
		return
	}

	err = eh.service.Update(ctx, int32(id), service.EmployeeUpdate{
		Name:         req.Name,
		Email:        req.Email,
		IDMattermost: req.IDMattermost,
	})
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, service.ErrEmployeeEmailExists) {
			WriteError(ctx, w, err, http.StatusConflict, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

// Delete removes an employee by ID
//
//	@Summary		Delete an employee
//	@Description	Remove an employee by providing the employee ID
//	@Tags			employees
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int					true	"Employee ID"
//	@Success		204	{object}	nil					"Employee deleted successfully"
//	@Failure		400	{object}	api.ErrorResponse	"Invalid employee ID"
//	@Failure		404	{object}	api.ErrorResponse	"Employee not found"
//	@Failure		500	{object}	api.ErrorResponse	"Internal server error"
//	@Router			/employees/{id} [delete]
func (eh *EmployeesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgEmployeeIdError)
		return
	}

	err = eh.service.Delete(ctx, int32(id))
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			WriteError(ctx, w, err, http.StatusNotFound, err.Error())
			return
		}

		WriteError(ctx, w, err, http.StatusInternalServerError, MsgInternalServerError)
		return
	}

	WriteResponse(ctx, w, http.StatusNoContent, nil)
}

func employeeToResponse(emp *domain.Employee) api.EmployeeResponse {
	projects := make([]api.ProjectResponse, len(emp.Projects))
	for i, p := range emp.Projects {
		var startedAt *string = nil
		var endedAt *string = nil

		if p.StartedAt.Valid {
			temp := p.StartedAt.Time.String()
			startedAt = &temp
		}

		if p.EndedAt.Valid {
			temp := p.EndedAt.Time.String()
			endedAt = &temp
		}

		projects[i] = api.ProjectResponse{
			ID:        p.ID,
			Name:      p.Name,
			StartedAt: startedAt,
			EndedAt:   endedAt,
			CreatedAt: p.CreatedAt.String(),
			UpdatedAt: p.UpdatedAt.String(),
		}
	}

	return api.EmployeeResponse{
		ID:           emp.ID,
		Name:         emp.Name,
		Email:        emp.Email,
		IDMattermost: emp.IDMattermost,
		CreatedAt:    emp.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    emp.UpdatedAt.Format(time.RFC3339),
		Projects:     projects,
	}
}

func employeesToResponse(employees []domain.Employee) []api.EmployeeResponse {
	responses := make([]api.EmployeeResponse, len(employees))
	for i, emp := range employees {
		responses[i] = employeeToResponse(&emp)
	}
	return responses
}
