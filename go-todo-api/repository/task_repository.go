package repository

import (
	"fmt"
	"sync"

	"go-todo-api/models"
)

type TaskRepository interface {
	EnsureSchema() error
	CreateTask(task models.Task) error
	GetAllTasks() ([]models.Task, error)
	GetTaskByID(id string) (*models.Task, error)
	UpdateTask(task models.Task) error
	DeleteTask(id string) error
}

type inMemoryTaskRepository struct {
	tasks map[string]models.Task
	mu    sync.RWMutex
}

func NewInMemoryTaskRepository() TaskRepository {
	return &inMemoryTaskRepository{
		tasks: make(map[string]models.Task),
	}
}

func (r *inMemoryTaskRepository) EnsureSchema() error {
	panic("unimplemented")
}

func (r *inMemoryTaskRepository) CreateTask(task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[task.ID]; exists {
		return fmt.Errorf("la tarea con ID %s ya existe", task.ID)
	}

	r.tasks[task.ID] = task
	return nil
}

func (r *inMemoryTaskRepository) GetAllTasks() ([]models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var allTasks []models.Task
	for _, task := range r.tasks {
		allTasks = append(allTasks, task)
	}

	return allTasks, nil
}

func (r *inMemoryTaskRepository) GetTaskByID(id string) (*models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	task, ok := r.tasks[id]
	if !ok {
		return nil, fmt.Errorf("tarea con ID %s no encontrada", id)
	}
	return &task, nil
}

func (r *inMemoryTaskRepository) UpdateTask(task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[task.ID]; !exists {
		return fmt.Errorf("tarea con ID %s no encontrada para actualizar", task.ID)
	}
	r.tasks[task.ID] = task
	return nil
}

func (r *inMemoryTaskRepository) DeleteTask(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[id]; !exists {
		return fmt.Errorf("tarea con ID %s no encontrada para eliminar", id)
	}
	delete(r.tasks, id)
	return nil
}
