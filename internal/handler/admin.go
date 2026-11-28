package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"task-manager-api/internal/models"
)

type AdminHandler struct {
	service AdminService
}

func NewAdminHandler(service AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}

func (h *AdminHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	_, companyID, _, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	created, err := h.service.CreateUser(r.Context(), companyID, req)
	if err != nil {
		handleAdminError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AdminHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	_, companyID, _, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	userID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || userID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	var req models.UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.service.UpdateRole(r.Context(), companyID, userID, req.Role); err != nil {
		handleAdminError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	actorID, companyID, _, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	userID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || userID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if err := h.service.DeleteUser(r.Context(), companyID, actorID, userID); err != nil {
		handleAdminError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminHandler) Stats(w http.ResponseWriter, r *http.Request) {
	_, companyID, _, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	stats, err := h.service.Stats(r.Context(), companyID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load statistics")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func handleAdminError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrInvalidEmail), errors.Is(err, models.ErrInvalidPassword), errors.Is(err, models.ErrInvalidRole):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrUserAlreadyExists):
		writeError(w, http.StatusConflict, "duplicate email")
	case errors.Is(err, models.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, models.ErrLastAdmin), errors.Is(err, models.ErrCannotDeleteSelf), errors.Is(err, models.ErrUserHasTasks):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
