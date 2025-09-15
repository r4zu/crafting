package repository

import (
	"context"
	"fmt"
	"time"

	"go-chat-app/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresMessageRepository struct {
	db *pgxpool.Pool
}

func NewPostgresMessageRepository(db *pgxpool.Pool) MessageRepository {
	return &postgresMessageRepository{db: db}
}

func (r *postgresMessageRepository) EnsureSchema() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(ctx, `
					CREATE TABLE IF NOT EXISTS messages (
									id VARCHAR(36) PRIMARY KEY,
									user_id VARCHAR(36) NOT NULL,
									room_id VARCHAR(36) NOT NULL,
									username VARCHAR(50) NOT NULL,
									content TEXT NOT NULL,
									created_at TIMESTAMP WITH TIME ZONE NOT NULL
					);
	`)
	return err
}

func (r *postgresMessageRepository) CreateMessage(message models.Message) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(ctx,
		"INSERT INTO messages (id, user_id, username, room_id, content, created_at) VALUES ($1, $2, $3, $4, $5, $6)",
		message.ID, message.UserID, message.Username, message.RoomID, message.Content, message.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("falló al insertar usuario: %w", err)
	}
	return nil
}

// GetMessagesByRoomID implements MessageRepository.
func (r *postgresMessageRepository) GetMessagesByRoomID(roomID string, limit int) ([]models.Message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(ctx, "SELECT id, user_id, username, room_id, content, created_at FROM messages WHERE room_id = $1 ORDER BY created_at DESC LIMIT $2", roomID, limit)
	if err != nil {
		return nil, fmt.Errorf("falló al obtener los mensajes: %w", err)
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		if err := rows.Scan(&msg.ID, &msg.UserID, &msg.Username, &msg.RoomID, &msg.Content, &msg.CreatedAt); err != nil {
			return nil, fmt.Errorf("falló al escanear la fila del mensaje: %w", err)
		}
		messages = append(messages, msg)
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	return messages, nil
}
