package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"go-todo-api/handlers"
	"go-todo-api/models"
	"go-todo-api/repository"
	"go-todo-api/services"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupTestDB(ctx context.Context) (*pgxpool.Pool, func(), error) {
	container, err := postgres.RunContainer(ctx,
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpassword"),
		postgres.WithDatabase("testdb"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections")),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo iniciar el contenedor de postgres: %w", err)
	}

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo obtener la cadena de conexión: %w", err)
	}

	dbPool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo crear el pool de conexiones: %w", err)
	}

	teardown := func() {
		dbPool.Close()
		container.Terminate(ctx)
	}

	return dbPool, teardown, nil
}

func setupRouter(dbPool *pgxpool.Pool) *mux.Router {
	taskRepo := repository.NewPostgresTaskRepository(dbPool)
	if err := taskRepo.EnsureSchema(); err != nil {
		slog.Error("Falló al crear el esquema en la base de datos de test", "error", err)
		os.Exit(1)
	}

	taskService := services.NewTaskService(taskRepo)
	taskHandlers := handlers.NewTaskHandlers(taskService, slog.Default())

	router := mux.NewRouter()
	router.HandleFunc("/tasks", taskHandlers.CreateTaskHandler).Methods("POST")
	router.HandleFunc("/tasks", taskHandlers.GetAllTasksHandler).Methods("GET")
	router.HandleFunc("/tasks/{id}", taskHandlers.GetTaskByIDHandler).Methods("GET")
	router.HandleFunc("/tasks/{id}", taskHandlers.UpdateTaskHandler).Methods("PUT")
	router.HandleFunc("/tasks/{id}", taskHandlers.DeleteTaskHandler).Methods("DELETE")

	return router
}

func TestMain(m *testing.M) {
	ctx := context.Background()
	dbPool, teardown, err := setupTestDB(ctx)
	if err != nil {
		slog.Error("Falló en la configuración de la base de datos de test", "error", err)
		os.Exit(1)
	}
	defer teardown()

	router := setupRouter(dbPool)
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		router.ServeHTTP(w, r)
		dbPool.Exec(context.Background(), "DELETE FROM tasks")
	})

	code := m.Run()
	os.Exit(code)
}

func TestTaskAPIIntegration(t *testing.T) {
	router := setupRouter()

	// --- Test POST /tasks (Create Task) ---
	t.Run("POST /tasks should create a new task", func(t *testing.T) {
		taskReq := models.CreateTaskRequest{
			Title:       "Integrate Tests",
			Description: "Write integration tests for the API",
		}
		body, _ := json.Marshal(taskReq)
		req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("Handler returned wrong status code: got %v want %v. Response: %s",
				status, http.StatusCreated, rr.Body.String())
		}

		var createdTask models.Task
		err := json.Unmarshal(rr.Body.Bytes(), &createdTask)
		if err != nil {
			t.Fatalf("Could not unmarshal response: %v", err)
		}
		if createdTask.Title != taskReq.Title || createdTask.ID == "" {
			t.Errorf("Created task mismatch or ID is empty. Got %+v", createdTask)
		}
	})

	t.Run("POST /tasks should return 400 for invalid input", func(t *testing.T) {
		taskReq := models.CreateTaskRequest{
			Title:       "Ab",
			Description: "Invalid task. ",
		}
		body, _ := json.Marshal(taskReq)
		req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("Handler returned wrong status code for invalid input: got %v want %v. Response: %s",
				status, http.StatusBadRequest, rr.Body.String())
		}
		var errResp handlers.ErrorResponse
		json.Unmarshal(rr.Body.Bytes(), &errResp)
		if !strings.Contains(errResp.Message, "Error de validación") {
			t.Errorf("Expected validation error message, got: %s", errResp.Message)
		}
	})

	// Helper to create a task and return its ID
	createTestTask := func(title, description string) string {
		taskReq := models.CreateTaskRequest{Title: title, Description: description}
		body, _ := json.Marshal(taskReq)
		req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		var createdTask models.Task
		json.Unmarshal(rr.Body.Bytes(), &createdTask)
		return createdTask.ID
	}

	// --- Test GET /tasks ---
	t.Run("GET /tasks should return all tasks", func(t *testing.T) {
		_ = createTestTask("Task for GET All", "Description for GET all")

		req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var tasks []models.Task
		err := json.Unmarshal(rr.Body.Bytes(), &tasks)
		if err != nil {
			t.Fatalf("Could not unmarshal response: %v", err)
		}
		if len(tasks) == 0 {
			t.Error("Expected tasks, got none")
		}
	})

	// --- Test GET /tasks/{id} ---
	t.Run("GET /tasks/{id} should return a specific task", func(t *testing.T) {
		id := createTestTask("Specific Task", "Description for specific task")
		req := httptest.NewRequest(http.MethodGet, "/tasks/"+id, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}
		var task models.Task
		json.Unmarshal(rr.Body.Bytes(), &task)
		if task.ID != id {
			t.Errorf("Expected task ID %s, got %s", id, task.ID)
		}
	})

	t.Run("GET /tasks/{id} should return 404 if not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/tasks/non-existent-id", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})

	// --- Test PUT /tasks/{id} ---
	t.Run("PUT /tasks/{id} should update a task", func(t *testing.T) {
		id := createTestTask("Task to Update", "Initial description")
		updateReq := models.UpdateTaskRequest{
			Title:       "Updated Task Title",
			Description: "Updated description",
			Completed:   ptr(true),
		}
		body, _ := json.Marshal(updateReq)
		req := httptest.NewRequest(http.MethodPut, "/tasks/"+id, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Handler returned wrong status code: got %v want %v. Response: %s",
				status, http.StatusOK, rr.Body.String())
		}
		var updatedTask models.Task
		json.Unmarshal(rr.Body.Bytes(), &updatedTask)
		if updatedTask.Title != updateReq.Title || updatedTask.Completed != *updateReq.Completed {
			t.Errorf("Task not updated correctly. Got %+v", updatedTask)
		}
	})

	t.Run("PUT /tasks/{id} should return 404 if task not found", func(t *testing.T) {
		updateReq := models.UpdateTaskRequest{Title: "Non Existent Update"}
		body, _ := json.Marshal(updateReq)
		req := httptest.NewRequest(http.MethodPut, "/tasks/non-existent-id", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})

	// --- Test DELETE /tasks/{id} ---
	t.Run("DELETE /tasks/{id} should delete a task", func(t *testing.T) {
		id := createTestTask("Task to Delete", "This one will be gone")
		req := httptest.NewRequest(http.MethodDelete, "/tasks/"+id, nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		getReq := httptest.NewRequest(http.MethodGet, "/tasks/"+id, nil)
		getRr := httptest.NewRecorder()
		router.ServeHTTP(getRr, getReq)
		if status := getRr.Code; status != http.StatusNotFound {
			t.Errorf("Expected 404 after deletion, got %v", status)
		}
	})

	t.Run("DELETE /tasks/{id} should return 404 if task not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/tasks/another-non-existent-id", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}

func ptr[T any](v T) *T {
	return &v
}
