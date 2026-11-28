package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"task-manager-api/internal/models"
)

type UserHandler struct {
	serviceU UserService
	auth     AuthService
}

func NewUserHandler(
	s UserService,
	auth AuthService,
) *UserHandler {

	return &UserHandler{
		serviceU: s,
		auth:     auth,
	}
}

func (h *UserHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	ctx := r.Context()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	created, err := h.serviceU.Register(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidEmail):
			writeError(w, http.StatusBadRequest, "invalid email")
		case errors.Is(err, models.ErrInvalidCompanyID):
			writeError(w, http.StatusBadRequest, "invalid company")
		case errors.Is(err, models.ErrInvalidPassword):
			writeError(w, http.StatusBadRequest, "invalid password")
		case errors.Is(err, models.ErrUserAlreadyExists):
			writeError(w, http.StatusConflict, "duplicate email")
		case errors.Is(err, models.ErrCompanyNotFound):
			writeError(w, http.StatusNotFound, "company not found")
		default:
			writeError(w, http.StatusInternalServerError, "could not create user")
		}
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	ctx := r.Context()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.serviceU.Login(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			writeError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	token, err := h.auth.GenerateToken(user.ID, user.CompanyID, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := ctx.Value(userIDContextKey).(int)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	me, err := h.serviceU.Me(ctx, userID)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			writeError(w, http.StatusUnauthorized, "user no longer exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, me)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	_, companyID, role, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if role != models.RoleAdmin && role != models.RoleManager {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	users, err := h.serviceU.List(r.Context(), companyID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list users")
		return
	}
	writeJSON(w, http.StatusOK, users)
}
