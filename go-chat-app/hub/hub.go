package hub

import (
	"log/slog"

	"go-chat-app/models"
	"go-chat-app/queue"
)

type Hub struct {
	clients       map[string]*Client
	broadcast     chan models.Message
	register      chan *Client
	unregister    chan *Client
	logger        *slog.Logger
	amqpPublisher *queue.MessagePublisher
}

func NewHub(logger *slog.Logger, amqpPublisher *queue.MessagePublisher) *Hub {
	return &Hub{
		clients:       make(map[string]*Client),
		broadcast:     make(chan models.Message),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		logger:        logger,
		amqpPublisher: amqpPublisher,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client.id] = client
			h.logger.Info("Nuevo cliente registrado", "id", client.id)

		case client := <-h.unregister:
			if _, ok := h.clients[client.id]; ok {
				delete(h.clients, client.id)
				close(client.send)
				h.logger.Info("Cliente desconectado", "id", client.id)
			}

		case message := <-h.broadcast:
			if err := h.amqpPublisher.PublishMessage(message); err != nil {
				h.logger.Error("Falló al publicar el mensaje en RabbitMQ", "error", err)
			}

			for _, client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client.id)
				}
			}
		}
	}
}
