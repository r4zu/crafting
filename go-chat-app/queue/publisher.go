package queue

import (
	"encoding/json"
	"fmt"
	"go-chat-app/models"

	"github.com/streadway/amqp"
)

type MessagePublisher struct {
	ch *amqp.Channel
}

func NewMessagePublisher(dsn string) (*MessagePublisher, func(), error) {
	conn, err := amqp.Dial(dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("falló al conectar a RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, nil, fmt.Errorf("falló al abrir un canal: %w", err)
	}

	_, err = ch.QueueDeclare(
		"chat_messages",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("falló al declarar la cola: %w", err)
	}

	cleanup := func() {
		ch.Close()
		conn.Close()
	}

	return &MessagePublisher{}, cleanup, nil
}

func (p *MessagePublisher) PublishMessage(message models.Message) error {
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("falló al serializar el mensaje: %w", err)
	}

	return p.ch.Publish(
		"",
		"chat_messages",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
