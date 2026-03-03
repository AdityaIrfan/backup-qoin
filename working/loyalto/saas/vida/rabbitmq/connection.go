package rabbitmq

import (
	"fmt"
	"log"
	"time"

	"vida/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Connection struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

var (
	rabbitConn *Connection
)

// Connect establishes a connection to RabbitMQ
func Connect() (*Connection, error) {
	if rabbitConn != nil && !rabbitConn.conn.IsClosed() {
		return rabbitConn, nil
	}

	cfg := config.AppConfig
	url := fmt.Sprintf("amqp://%s:%s@%s:%s%s",
		cfg.RabbitMQUser,
		cfg.RabbitMQPassword,
		cfg.RabbitMQHost,
		cfg.RabbitMQPort,
		cfg.RabbitMQVHost,
	)

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	rabbitConn = &Connection{
		conn:    conn,
		channel: channel,
	}

	log.Println("Successfully connected to RabbitMQ")
	return rabbitConn, nil
}

// GetChannel returns the RabbitMQ channel
func (c *Connection) GetChannel() *amqp.Channel {
	return c.channel
}

// DeclareQueue declares a queue if it doesn't exist
func (c *Connection) DeclareQueue(name string, durable bool) error {
	_, err := c.channel.QueueDeclare(
		name,    // queue name
		durable, // durable
		false,   // delete when unused
		false,   // exclusive
		false,   // no-wait
		nil,     // arguments
	)
	return err
}

// Publish sends a message to a queue
func (c *Connection) Publish(queueName string, message []byte) error {
	err := c.DeclareQueue(queueName, true)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	return c.channel.Publish(
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         message,
		},
	)
}

// Consume starts consuming messages from a queue
func (c *Connection) Consume(queueName string, handler func([]byte) error) error {
	err := c.DeclareQueue(queueName, true)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	msgs, err := c.channel.Consume(
		queueName, // queue
		"",        // consumer
		false,     // auto-ack
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	go func() {
		for msg := range msgs {
			if err := handler(msg.Body); err != nil {
				log.Printf("Error processing message: %v", err)
				msg.Nack(false, true) // Requeue on error
			} else {
				msg.Ack(false)
			}
		}
	}()

	log.Printf("Started consuming messages from queue: %s", queueName)
	return nil
}

// Close closes the RabbitMQ connection
func (c *Connection) Close() error {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// GetConnection returns the global RabbitMQ connection
func GetConnection() (*Connection, error) {
	if rabbitConn == nil || rabbitConn.conn.IsClosed() {
		return Connect()
	}
	return rabbitConn, nil
}
