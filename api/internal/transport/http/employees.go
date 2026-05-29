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

type EmployeeService interface {
	Get(ctx context.Context, id int32) (*domain.Employee, error)
	Create(ctx context.Context, cr service.EmployeeCreate) error
	List(ctx context.Context, f service.EmployeeFilter) ([]domain.Employee, error)
	Update(ctx context.Context, id int32, upd service.EmployeeUpdate) error
	Delete(ctx context.Context, id int32) error
}

func NewEmployeesHandler(s EmployeeService) *EmployeesHandler {
	return &EmployeesHandler{service: s}
}

type EmployeesHandler struct {
	service EmployeeService
}

func (eh *EmployeesHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		WriteError(ctx, w, ErrBadId, http.StatusBadRequest, MsgEmployeeIdError)
		return
	}

	employee, err := eh.service.Get(ctx, int32(id))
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

// func (eh *EmployeesHandler) List(w http.ResponseWriter, r *http.Request) {
// 	ctx := r.Context()

// 	filter := service.EmployeeFilter{
// 		Limit:  100,
// 		Offset: 0,
// 	}

// 	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
// 		limit, err := strconv.ParseInt(limitStr, 10, 32)
// 		if err != nil || limit <= 0 || limit > 1000 {
// 			WriteError(ctx, w, errors.New("invalid limit"), http.StatusBadRequest, "limit must be a positive integer between 1 and 1000")
// 			return
// 		}
// 		filter.Limit = int32(limit)
// 	}

// 	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
// 		offset, err := strconv.ParseInt(offsetStr, 10, 32)
// 		if err != nil || offset < 0 {
// 			WriteError(ctx, w, errors.New("invalid offset"), http.StatusBadRequest, "offset must be a non-negative integer")
// 			return
// 		}
// 		filter.Offset = int32(offset)
// 	}

// 	employees, err := eh.service.List(ctx, filter)
// 	if err != nil {
// 		WriteError(ctx, w, err, http.StatusInternalServerError, "failed to list employees")
// 		return
// 	}

// 	responses := make([]EmployeeResponse, len(employees))
// 	for i, emp := range employees {
// 		responses[i] = employeeToResponse(emp)
// 	}

// 	WriteResponse(ctx, w, http.StatusOK, map[string]interface{}{
// 		"data":   responses,
// 		"limit":  filter.Limit,
// 		"offset": filter.Offset,
// 		"total":  len(employees),
// 	})
// }

func (eh *EmployeesHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	WriteError(ctx, w, ErrNotImplemented, http.StatusBadRequest, ErrNotImplemented.Error())
}

// TODO: add go-validator
func (eh *EmployeesHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req api.EmployeeCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(ctx, w, errors.New("invalid JSON"), http.StatusBadRequest, "failed to parse request body")
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		WriteError(ctx, w, errors.New("name is required"), http.StatusBadRequest, "name is required")
		return
	}

	if req.Email == "" {
		WriteError(ctx, w, errors.New("email is required"), http.StatusBadRequest, "email is required")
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

// TODO: add explicit and implicit null differentiation
func (eh *EmployeesHandler) Patch(w http.ResponseWriter, r *http.Request) {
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
		WriteError(ctx, w, errors.New("invalid JSON"), http.StatusBadRequest, "failed to parse request body")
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
	return api.EmployeeResponse{
		ID:           emp.ID,
		Name:         emp.Name,
		Email:        emp.Email,
		IDMattermost: emp.IDMattermost,
		CreatedAt:    emp.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    emp.UpdatedAt.Format(time.RFC3339),
	}
}
