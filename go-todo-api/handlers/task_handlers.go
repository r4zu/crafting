package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"go-todo-api/models"
	"go-todo-api/services"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)

type ErrorResponse struct {
	Message string   `json:"message"`
	Errors  []string `json:"errors,omitempty"`
}

type TaskHandlers struct {
	service services.TaskService
	logger  *slog.Logger
}

func NewTaskHandlers(s services.TaskService, l *slog.Logger) *TaskHandlers {
	return &TaskHandlers{
		service: s,
		logger:  l,
	}
}

func (h *TaskHandlers) sendJSONError(w http.ResponseWriter, message string, details []string, statusCode int, logMsg string, err error) {
	h.logger.Error(logMsg, "error", err, "status", statusCode, "message", message, "details", details)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{
		Message: message,
		Errors:  details,
	})
}

func (h *TaskHandlers) handleServiceError(w http.ResponseWriter, err error, action string) {
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		var errDetails []string
		for _, fieldErr := range validationErrors {
			errDetails = append(errDetails, fmt.Sprintf("Campo '%s' falló la validación: '%s'", fieldErr.Field(), fieldErr.Tag()))
		}
		h.sendJSONError(w, "Error de validación", errDetails, http.StatusBadRequest, fmt.Sprintf("VALIDATION_ERROR_%s", action), err)
		return
	}

	if strings.Contains(err.Error(), "no encontrada") {
		h.sendJSONError(w, "Recurso no encontrado", nil, http.StatusNotFound, fmt.Sprintf("NOT_FOUND_%s", action), err)
		return
	}

	if strings.Contains(err.Error(), "ya existe") {
		h.sendJSONError(w, "Conflicto: el recurso ya existe", nil, http.StatusConflict, fmt.Sprintf("CONFLICT_%s", action), err)
		return
	}

	h.sendJSONError(w, "Error interno del servidor", nil, http.StatusInternalServerError, fmt.Sprintf("INTERNAL_SERVER_ERROR_%s", action), err)
}

func (h *TaskHandlers) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendJSONError(w, "Método no permitido", nil, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		return
	}

	var req models.CreateTaskRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.sendJSONError(w, fmt.Sprintf("Error al decodificar la solicitud: %v", err), nil, http.StatusBadRequest, "BAD_REQUEST_DECODE", err)
		return
	}

	newTask, err := h.service.CreateNewTask(req)
	if err != nil {
		h.handleServiceError(w, err, "CREATE_TASK")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
}

func (h *TaskHandlers) GetAllTasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendJSONError(w, "Método no permitido", nil, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		return
	}

	tasks, err := h.service.RetrieveAllTasks()
	if err != nil {
		h.handleServiceError(w, err, "GET_ALL_TASKS")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tasks)
}

func (h *TaskHandlers) GetTaskByIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendJSONError(w, "Método no permitido", nil, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		return
	}

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		h.sendJSONError(w, "ID de tarea no proporcionado en la URL", nil, http.StatusBadRequest, "MISSING_ID", nil)
		return
	}

	task, err := h.service.GetTask(id)
	if err != nil {
		h.handleServiceError(w, err, "GET_TASK_BY_ID")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandlers) UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		h.sendJSONError(w, "Método no permitido", nil, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		return
	}

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		h.sendJSONError(w, "ID de tarea no proporcionado en la URL", nil, http.StatusBadRequest, "MISSING_ID_UPDATE", nil)
		return
	}

	var req models.UpdateTaskRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.sendJSONError(w, fmt.Sprintf("Error al decodificar la solicitud: %v", err), nil, http.StatusBadRequest, "BAD_REQUEST_UPDATE_DECODE", err)
		return
	}

	updateTask, err := h.service.UpdateExistingTask(id, req)
	if err != nil {
		h.handleServiceError(w, err, "UPDATE_TASK")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updateTask)
}

func (h *TaskHandlers) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		h.sendJSONError(w, "Método no permitido", nil, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		return
	}

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		h.sendJSONError(w, "ID de tarea no proporcionado en la URL", nil, http.StatusBadRequest, "MISSING_ID_DELETE", nil)
		return
	}

	err := h.service.DeleteTaskByID(id)
	if err != nil {
		h.handleServiceError(w, err, "DELETE_TASK")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
