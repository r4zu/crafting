package repository

import (
	"context"
	"fmt"
	"time"

	"go-todo-api/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresTaskRepository struct {
	db *pgxpool.Pool
}

func NewPostgresTaskRepository(db *pgxpool.Pool) TaskRepository {
	return &postgresTaskRepository{db: db}
}

func (r *postgresTaskRepository) EnsureSchema() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(ctx, `
					CREATE TABLE IF NOT EXISTS tasks (
									id VARACHAR(36) PRIMARY KEY,
									title VARCHAR(100) NOT NULL,
									description TEXT,
									completed BOOLEAN NOT NULL DEFAULT FALSE,
									created_at TIMESTAMP WITH TIME ZONE NOT NULL
					);
	`)
	if err != nil {
		return fmt.Errorf("falló al crear la tabla 'tasks': %w", err)
	}
	return nil
}

func (r *postgresTaskRepository) CreateTask(task models.Task) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(ctx,
		"INSERT INTO tasks (id, title, description, completed, created_at) VALUES ($1, $2, $3, $4, $5)",
		task.ID, task.Title, task.Description, task.Completed, task.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("falló al insertar la tarea: %w", err)
	}
	return nil
}

func (r *postgresTaskRepository) GetAllTasks() ([]models.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(ctx, "SELECT id, title, description, completed, created_at FROM tasks ORDER BY created_at DESC")
	if err != nil {
		return nil, fmt.Errorf("falló al obtener todas las tareas: %w", err)
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Completed, &task.CreatedAt); err != nil {
			return nil, fmt.Errorf("falló al escanear la fila de la tarea: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *postgresTaskRepository) GetTaskByID(id string) (*models.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var task models.Task
	err := r.db.QueryRow(ctx, "SELECT id, title, description, completed, created_at FROM tasks WHERE id = $1", id).
		Scan(&task.ID, &task.Title, &task.Description, &task.Completed, &task.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("falló al obtener la tarea con ID %s: %w", id, err)
	}
	return &task, nil
}

func (r *postgresTaskRepository) UpdateTask(task models.Task) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := r.db.Exec(ctx,
		"UPDATE tasks SET title = $1, description = $2, completed = $3 WHERE id = $4",
		task.Title, task.Description, task.Completed, task.ID,
	)
	if err != nil {
		return fmt.Errorf("falló al actualizar la tarea: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("tarea con ID %s no encontrada para actualizar", task.ID)
	}

	return nil
}

func (r *postgresTaskRepository) DeleteTask(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := r.db.Exec(ctx, "DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("falló al eliminar la tarea: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("tarea con ID %s no encontrada para eliminar", id)
	}

	return nil
}
