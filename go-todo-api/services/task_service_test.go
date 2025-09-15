package services_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go-todo-api/models"
	"go-todo-api/services"
)

type MockTaskRepository struct {
	EnsureSchemaFunc func() error
	CreateTaskFunc   func(task models.Task) error
	GetAllTasksFunc  func() ([]models.Task, error)
	GetTaskByIDFunc  func(id string) (*models.Task, error)
	UpdateTaskFunc   func(task models.Task) error
	DeleteTaskFunc   func(id string) error
}

func (m *MockTaskRepository) EnsureSchema() error {
	panic("unimplemented")
}

func (m *MockTaskRepository) CreateTask(task models.Task) error {
	return m.CreateTaskFunc(task)
}

func (m *MockTaskRepository) GetAllTasks() ([]models.Task, error) {
	return m.GetAllTasksFunc()
}

func (m *MockTaskRepository) GetTaskByID(id string) (*models.Task, error) {
	return m.GetTaskByIDFunc(id)
}

func (m *MockTaskRepository) UpdateTask(task models.Task) error {
	return m.UpdateTaskFunc(task)
}

func (m *MockTaskRepository) DeleteTask(id string) error {
	return m.DeleteTaskFunc(id)
}

func TestBasicTaskService(t *testing.T) {
	// --- Test CreateNewTask ---
	t.Run("CreateNewTask should create a task with valid input", func(t *testing.T) {
		mockRepo := &MockTaskRepository{
			CreateTaskFunc: func(task models.Task) error {
				return nil
			},
		}
		service := services.NewTaskService(mockRepo)

		req := models.CreateTaskRequest{
			Title:       "New Service Task",
			Description: "Description for service task",
		}

		task, err := service.CreateNewTask(req)
		if err != nil {
			t.Fatalf("CreateNewTask failed: %v", err)
		}
		if task.ID == "" {
			t.Error("Task ID should not be empty")
		}
		if task.Title != req.Title {
			t.Errorf("Expected title %s, Got %s", req.Title, task.Title)
		}
	})

	t.Run("CreateNewTask should return validation error for empty title", func(t *testing.T) {
		mockRepo := &MockTaskRepository{}
		service := services.NewTaskService(mockRepo)

		req := models.CreateTaskRequest{
			Title:       "",
			Description: "Description for invalid task",
		}

		_, err := service.CreateNewTask(req)
		if err == nil {
			t.Fatalf("CreateNewTask did not return error for empty title")
		}
		if !strings.Contains(err.Error(), "error de validación") {
			t.Errorf("Expected validation error, Got: %v", err)
		}
	})

	t.Run("CreateNewTask should return error if repository fails", func(t *testing.T) {
		mockRepo := &MockTaskRepository{
			CreateTaskFunc: func(task models.Task) error {
				return errors.New("error de DB simulado")
			},
		}
		service := services.NewTaskService(mockRepo)

		req := models.CreateTaskRequest{
			Title:       "Task to fail",
			Description: "Description",
		}

		_, err := service.CreateNewTask(req)
		if err == nil {
			t.Fatalf("CreateNewTask did not return error when repo fails")
		}
		expectedError := "falló al guardar la tarea en el repositorio: error de DB simulado"
		if err.Error() != expectedError {
			t.Errorf("Expected error '%q', Got: %q", expectedError, err.Error())
		}
	})

	// --- Test RetrieveAllTasks ---
	t.Run("RetrieveAllTasks should return all tasks from repository", func(t *testing.T) {
		expectedTasks := []models.Task{
			{ID: "1", Title: "Task One"},
			{ID: "2", Title: "Task Two"},
		}
		mockRepo := &MockTaskRepository{
			GetAllTasksFunc: func() ([]models.Task, error) {
				return expectedTasks, nil
			},
		}
		service := services.NewTaskService(mockRepo)

		tasks, err := service.RetrieveAllTasks()
		if err != nil {
			t.Fatalf("RetrieveAllTasks failed: %v", err)
		}
		if len(tasks) != len(expectedTasks) {
			t.Errorf("Expected %d tasks, Got %d", len(expectedTasks), len(tasks))
		}
		if tasks[0].ID != expectedTasks[0].ID {
			t.Errorf("Task mismatch")
		}
	})

	// ---Test GetTask ---
	t.Run("GetTask should return task if found", func(t *testing.T) {
		expectedTask := &models.Task{ID: "123", Title: "Found Task"}
		mockRepo := &MockTaskRepository{
			GetTaskByIDFunc: func(id string) (*models.Task, error) {
				if id == "123" {
					return expectedTask, nil
				}
				return nil, errors.New("not found")
			},
		}
		service := services.NewTaskService(mockRepo)

		task, err := service.GetTask("123")
		if err != nil {
			t.Fatalf("GetTask failed: %v", err)
		}
		if task.ID != expectedTask.ID {
			t.Errorf("Expected task ID %s, Got %s", expectedTask.ID, task.ID)
		}
	})
	t.Run("GetTask should return error if not found", func(t *testing.T) {
		mockRepo := &MockTaskRepository{
			GetTaskByIDFunc: func(id string) (*models.Task, error) {
				return nil, errors.New("tarea con ID non-existent-id no encontrada")
			},
		}
		service := services.NewTaskService(mockRepo)

		_, err := service.GetTask("non-existent-id")
		if err == nil {
			t.Fatalf("GetTask did not return error for non-existent ID")
		}
		if !strings.Contains(err.Error(), "no encontrada") {
			t.Errorf("Expected 'not found' error, Got: %v", err)
		}
	})

	// --- Test UpdateExistingTask ---
	t.Run("UpdateExistingTask should update a task with valid input", func(t *testing.T) {
		originalTask := &models.Task{ID: "1", Title: "Old Title", Description: "Old Description", Completed: false, CreatedAt: time.Now()}
		mockRepo := &MockTaskRepository{
			GetTaskByIDFunc: func(id string) (*models.Task, error) {
				if id == "1" {
					return originalTask, nil
				}
				return nil, errors.New("not found")
			},
			UpdateTaskFunc: func(task models.Task) error {
				return nil
			},
		}
		service := services.NewTaskService(mockRepo)

		req := models.UpdateTaskRequest{
			Title:       "Updated Title",
			Description: "Updated Description",
			Completed:   ptr(true),
		}

		updatedTask, err := service.UpdateExistingTask("1", req)
		if err != nil {
			t.Fatalf("UpdateExistingTask failed: %v", err)
		}
		if updatedTask.Title != req.Title || updatedTask.Description != req.Description || !updatedTask.Completed {
			t.Errorf("Task was not updated correctly. Got: %+v", updatedTask)
		}
	})
}

func ptr[T any](v T) *T {
	return &v
}
