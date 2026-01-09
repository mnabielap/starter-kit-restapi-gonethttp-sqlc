package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"starter-kit-restapi-gonethttp-sqlc/internal/dto"
	"starter-kit-restapi-gonethttp-sqlc/internal/services"
	"starter-kit-restapi-gonethttp-sqlc/pkg/response"
	"starter-kit-restapi-gonethttp-sqlc/pkg/validator"

	"github.com/google/uuid"
)

type UserHandler struct {
	service services.UserService
}

func NewUserHandler(s services.UserService) *UserHandler {
	return &UserHandler{service: s}
}

// CreateUser - Admin Only
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if errs := validator.ValidateStruct(req); errs != nil {
		response.JSON(w, http.StatusBadRequest, map[string]interface{}{
			"status": "error",
			"code":   400,
			"errors": errs,
		})
		return
	}

	user, err := h.service.CreateUser(r.Context(), req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return User object directly at root
	response.JSON(w, http.StatusCreated, user)
}

// GetUserByID
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	user, err := h.service.GetUserByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	// Return User object directly at root
	response.JSON(w, http.StatusOK, user)
}

// GetUsers - List with Advanced Search, Filter, Sort, Pagination
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Extract Filters
	filters := dto.UserListFilters{
		Search: query.Get("search"),
		Scope:  query.Get("scope"),
		Role:   query.Get("role"),
		SortBy: query.Get("sortBy"),
		Page:   page,
		Limit:  limit,
	}

	users, total, err := h.service.GetUsers(r.Context(), filters)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return results directly at root for pagination tests
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"results": users,
		"page":    page,
		"limit":   limit,
		"total":   total,
	})
}

// UpdateUser
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	var req dto.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := h.service.UpdateUser(r.Context(), id, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, user)
}

// DeleteUser
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid User ID")
		return
	}

	if err := h.service.DeleteUser(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 204 No Content should not have a body
	w.WriteHeader(http.StatusNoContent)
}