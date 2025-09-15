package repository

import "go-chat-app/models"

type UserRepository interface {
	CreateUser(user models.User) error
	FindByUsername(username string) (*models.User, error)
	EnsureSchema() error
}

type MessageRepository interface {
	CreateMessage(message models.Message) error
	GetMessagesByRoomID(roomID string, limit int) ([]models.Message, error)
	EnsureSchema() error
}
