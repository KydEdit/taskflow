package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"task-manager-api/internal/models"
)

type TaskHandler struct {
	serviceT TaskService
}

func NewTaskHandler(s TaskService) *TaskHandler {
	return &TaskHandler{
		serviceT: s,
	}
}

func getAuth(r *http.Request) (userID, companyID int, role string, ok bool) {
	userID, ok = r.Context().Value(userIDContextKey).(int)
	if !ok {
		return 0, 0, "", false
	}
	companyID, ok = r.Context().Value(companyIDContextKey).(int)
	if !ok {
		return 0, 0, "", false
	}
	role, ok = r.Context().Value(roleContextKey).(string)
	if !ok {
		return 0, 0, "", false
	}
	return userID, companyID, role, true
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, companyID, role, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var task models.UserTasks
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	created, err := h.serviceT.Create(ctx, userID, companyID, role, task)
	if err != nil {
		handleTaskError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, companyID, role, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		tasks, err := h.serviceT.Search(ctx, userID, companyID, role)
		if err != nil {
			handleTaskError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, tasks)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id format")
		return
	}

	task, err := h.serviceT.SearchTask(ctx, userID, companyID, role, id)
	if err != nil {
		handleTaskError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, companyID, role, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id format")
		return
	}

	if err := h.serviceT.Delete(ctx, userID, companyID, role, id); err != nil {
		handleTaskError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) EditTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, companyID, role, ok := getAuth(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id format")
		return
	}

	var task models.UserTasks
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.serviceT.Update(ctx, userID, companyID, role, id, task); err != nil {
		handleTaskError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleTaskError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrTaskNotFound):
		writeError(w, http.StatusNotFound, "task not found")
	case errors.Is(err, models.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, models.ErrInvalidTitle),
		errors.Is(err, models.ErrInvalidDescription),
		errors.Is(err, models.ErrInvalidStatus),
		errors.Is(err, models.ErrInvalidPriority),
		errors.Is(err, models.ErrInvalidAssignee),
		errors.Is(err, models.ErrInvalidDeadline):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
