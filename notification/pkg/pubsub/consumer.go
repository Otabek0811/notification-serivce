package pubsub

import (
	"GolandProjects/notification/internal/entity"
	"GolandProjects/notification/pkg/logger"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/streadway/amqp"
)

// Consumer ...
type Consumer struct {
	consumerName string
	channel      *amqp.Channel
	exchangeName string
	routingKey   string
	queueName    string
	handler      func(amqp.Delivery) entity.SocketResponse
	messages     <-chan amqp.Delivery
	errors       chan error
	log          logger.Logger
}

// AddConsumer ...
func (rmq *RMQ) AddConsumer(consumerName, exchangeName, queueName, routingKey string, handler func(amqp.Delivery) entity.SocketResponse) {
	if rmq.consumers[consumerName] != nil {
		panic(errors.New("consumer with the same name already exists: " + consumerName))
	}

	ch, err := rmq.conn.Channel()
	if err != nil {
		panic(err)
	}

	err = declareExchange(ch, exchangeName)
	if err != nil {
		fmt.Printf("Exchange Declare: %s", err.Error())
		panic(err)
	}

	q, err := declareQueue(ch, queueName)
	if err != nil {
		panic(err)
	}

	err = ch.QueueBind(
		q.Name,
		routingKey,
		exchangeName,
		false,
		nil,
	)
	if err != nil {
		panic(err)
	}

	err = ch.Qos(1, 0, false)
	if err != nil {
		panic(err)
	}

	messages, err := ch.Consume(
		queueName,
		consumerName,
		false,
		false,
		false,
		true,
		nil,
	)

	if err != nil {
		panic(err)
	}

	rmq.consumers[consumerName] = &Consumer{
		consumerName: consumerName,
		channel:      ch,
		exchangeName: exchangeName,
		routingKey:   routingKey,
		queueName:    queueName,
		handler:      handler,
		messages:     messages,
		errors:       rmq.consumerErrors,
	}
}

// Start ...
func (c *Consumer) Start(ctx context.Context) {
	go c.ReadErrors()

	for {
		select {
		case msg, ok := <-c.messages:
			if !ok {
				panic(errors.New("error while reading consumer messages"))
			} else {
				resp := c.handler(msg)
				resp.CorrelationID = msg.MessageId

				b, e := json.Marshal(resp)

				var respToSocket amqp.Publishing

				if e != nil {
					c.errors <- e
				} else {
					respToSocket = amqp.Publishing{
						Headers:       msg.Headers,
						Type:          "JSON",
						ContentType:   "application/json",
						DeliveryMode:  amqp.Persistent,
						CorrelationId: msg.MessageId,
						Body:          b,
					}
				}

				if len(resp.Error.Code) > 0 {
					c.pushReplay(msg.ReplyTo, respToSocket)
					err := msg.Nack(false, false)
					if err != nil {
						c.errors <- e
					}
				} else {
					c.pushReplay(msg.ReplyTo, respToSocket)
					err := msg.Ack(false)
					if err != nil {
						c.errors <- e
					}
				}
			}
		case <-ctx.Done():
			{
				err := c.channel.Cancel("", true)

				if err != nil {
					c.errors <- err
				}
				panic("context done")
			}
		}
	}
}

// PushReplay ...
func (c *Consumer) pushReplay(replyTo string, msg amqp.Publishing) {

	err := c.channel.Publish(
		c.exchangeName,
		replyTo,
		false,
		false,
		msg,
	)

	if err != nil {
		c.errors <- err
	}
}

func (c *Consumer) ReadErrors() {
	for err := range c.errors {
		c.log.Error("consumer error: ", err)
	}
}
