package services

import (
	"go-chat-app/models"
	"go-chat-app/repository"
)

type ChatService interface {
	GetMessageHistory(roomID string, limit int) ([]models.Message, error)
}

type chatService struct {
	messageRepo repository.MessageRepository
}

func NewChatService(messageRepo repository.MessageRepository) ChatService {
	return &chatService{messageRepo: messageRepo}
}

func (s *chatService) GetMessageHistory(roomID string, limit int) ([]models.Message, error) {
	return s.messageRepo.GetMessagesByRoomID(roomID, limit)
}
