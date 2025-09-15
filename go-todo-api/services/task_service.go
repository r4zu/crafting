package services

import (
	"fmt"
	"time"

	"go-todo-api/models"
	"go-todo-api/repository"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

type TaskService interface {
	CreateNewTask(req models.CreateTaskRequest) (*models.Task, error)
	RetrieveAllTasks() ([]models.Task, error)
	GetTask(id string) (*models.Task, error)
	UpdateExistingTask(id string, req models.UpdateTaskRequest) (*models.Task, error)
	DeleteTaskByID(id string) error
}

type basicTaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &basicTaskService{
		repo: repo,
	}
}

func (s *basicTaskService) CreateNewTask(req models.CreateTaskRequest) (*models.Task, error) {
	if err := validate.Struct(req); err != nil {
		return nil, fmt.Errorf("error de validación de la tarea: %w", err)
	}

	newTask := models.Task{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
		CreatedAt:   time.Now(),
	}

	err := s.repo.CreateTask(newTask)
	if err != nil {
		return nil, fmt.Errorf("falló al guardar la tarea en el repositorio: %w", err)
	}

	return &newTask, nil
}

func (s *basicTaskService) RetrieveAllTasks() ([]models.Task, error) {
	tasks, err := s.repo.GetAllTasks()
	if err != nil {
		return nil, fmt.Errorf("falló al recuperar las tareas del repositorio: %w", err)
	}
	return tasks, nil
}

func (s *basicTaskService) GetTask(id string) (*models.Task, error) {
	if id == "" {
		return nil, fmt.Errorf("ID de tarea no puede estar vacío")
	}
	task, err := s.repo.GetTaskByID(id)
	if err != nil {
		return nil, fmt.Errorf("falló al obtener la tarea: %w", err)
	}
	return task, nil
}

func (s *basicTaskService) UpdateExistingTask(id string, req models.UpdateTaskRequest) (*models.Task, error) {
	if id == "" {
		return nil, fmt.Errorf("ID de tarea no puede estar vacío para actualizar")
	}

	if err := validate.Struct(req); err != nil {
		return nil, fmt.Errorf("error de validación de la actualización: %w", err)
	}

	existingTask, err := s.repo.GetTaskByID(id)
	if err != nil {
		return nil, fmt.Errorf("tarea con ID %s no encontrada para actualizar: %w", id, err)
	}

	if req.Title != "" {
		existingTask.Title = req.Title
	}
	if req.Description != "" {
		existingTask.Description = req.Description
	}
	if req.Completed != nil {
		existingTask.Completed = *req.Completed
	}

	err = s.repo.UpdateTask(*existingTask)
	if err != nil {
		return nil, fmt.Errorf("falló al actualizar la tarea en el repositorio: %w", err)
	}

	return existingTask, nil
}

func (s *basicTaskService) DeleteTaskByID(id string) error {
	if id == "" {
		return fmt.Errorf("ID de tarea no puede estar vacío para eliminar")
	}
	err := s.repo.DeleteTask(id)
	if err != nil {
		return fmt.Errorf("falló al eliminar la tarea: %w", err)
	}
	return nil
}
