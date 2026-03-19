package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/w-tianshui/task-api/internal/model"
	"github.com/w-tianshui/task-api/internal/repository"
	"github.com/w-tianshui/task-api/internal/response"
	"github.com/w-tianshui/task-api/internal/service"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func (h *TaskHandler) Health(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *TaskHandler) Tasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		response.JSON(w, http.StatusOK, h.service.ListTasks())
	case http.MethodPost:
		var req model.CreateTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid json body")
			return
		}

		task, err := h.service.CreateTask(req)
		if err != nil {
			if errors.Is(err, service.ErrInvalidTitle) {
				response.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			response.Error(w, http.StatusInternalServerError, "failed to create task")
			return
		}

		response.JSON(w, http.StatusCreated, task)
	default:
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *TaskHandler) FinishTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	idPart := strings.TrimPrefix(r.URL.Path, "/tasks/")
	idPart = strings.TrimSuffix(idPart, "/done")
	idPart = strings.Trim(idPart, "/")

	id, err := strconv.ParseInt(idPart, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid task id")
		return
	}

	task, err := h.service.FinishTask(id)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to update task")
		return
	}

	response.JSON(w, http.StatusOK, task)
}
