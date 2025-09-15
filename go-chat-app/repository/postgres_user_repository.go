package repository

import (
	"context"
	"fmt"
	"time"

	"go-chat-app/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresUserRepository struct {
	db *pgxpool.Pool
}

func NewPostgresUserRepository(db *pgxpool.Pool) UserRepository {
	return &postgresUserRepository{db: db}
}

func (r *postgresUserRepository) EnsureSchema() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(ctx, `
					CREATE TABLE IF NOT EXISTS users (
									id VARCHAR(36) PRIMARY KEY,
									username VARCHAR(50) UNIQUE NOT NULL,
									password TEXT NOT NULL,
									created_at TIMESTAMP WITH TIME ZONE NOT NULL
					);
	`)
	return err
}

func (r *postgresUserRepository) CreateUser(user models.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(ctx,
		"INSERT INTO users (id, username, password, created_at) VALUES ($1, $2, $3, $4)",
		user.ID, user.Username, user.Password, user.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("falló al insertar usuario: %w", err)
	}
	return nil
}

func (r *postgresUserRepository) FindByUsername(username string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	err := r.db.QueryRow(ctx, "SELECT id, username, password, created_at FROM users WHERE username = $1", username).
		Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("usuario no encontrado: %w", err)
	}
	return &user, nil
}
