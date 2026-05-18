package helpers

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// AMQPMessage is the standard message envelope published to a queue
type AMQPMessage struct {
	Type            string      `json:"type"`
	Data            interface{} `json:"data"`
	UniqId          string      `json:"uniqId,omitempty"`
	ExecuteDateTime string      `json:"executeDateTime,omitempty"`
}

// PubMessage publishes a persistent message to a RabbitMQ queue.
func PubMessage(queueName string, msgType string, data interface{}, uniqId string) error {
	amqpURL := os.Getenv("AMQP_URL")
	if amqpURL == "" {
		return fmt.Errorf("AMQP_URL is not configured")
	}

	heartbeat := os.Getenv("AMQP_HEARTBEAT")
	if heartbeat == "" {
		heartbeat = "60"
	}

	connURL := fmt.Sprintf("%s?heartbeat=%s", amqpURL, heartbeat)

	conn, err := amqp.Dial(connURL)
	if err != nil {
		log.Printf("[error][%s] amqp connect failed. queue: %s. type: %s. error: %v",
			now(), queueName, msgType, err)
		return fmt.Errorf("failed to connect to AMQP: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("[error][%s] amqp channel failed. queue: %s. type: %s. error: %v",
			now(), queueName, msgType, err)
		return fmt.Errorf("failed to open channel: %v", err)
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(
		queueName,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,   // args
	)
	if err != nil {
		log.Printf("[error][%s] amqp queue declare failed. queue: %s. error: %v",
			now(), queueName, err)
		return fmt.Errorf("failed to declare queue: %v", err)
	}

	msg := AMQPMessage{
		Type:            msgType,
		Data:            data,
		UniqId:          uniqId,
		ExecuteDateTime: now(),
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	err = ch.Publish(
		"",        // exchange (default)
		queueName, // routing key = queue name
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
		},
	)
	if err != nil {
		log.Printf("[error][%s] amqp publish failed. queue: %s. type: %s. error: %v",
			now(), queueName, msgType, err)
		return fmt.Errorf("failed to publish message: %v", err)
	}

	log.Printf("[debug][%s] amqp published. queue: %s. type: %s. uniqId: %s. value: %s",
		now(), queueName, msgType, uniqId, string(body))

	return nil
}

func now() string {
	return time.Now().Format(time.RFC3339)
}
