package notification

import (
	"GolandProjects/notification/config"
	"GolandProjects/notification/internal/usecase"
	"GolandProjects/notification/pkg/grpcserver/client"
	"GolandProjects/notification/pkg/logger"
	"GolandProjects/notification/pkg/pubsub"
)

// Notification ...
type Notification struct {
	cfg        *config.Config
	log        *logger.Logger
	useCase    *usecase.UseCase
	rmq        *pubsub.RMQ
	grpcClient *client.GrpcClient
}

// New ...
func New(cfg *config.Config, log *logger.Logger, useCase *usecase.UseCase, rmq *pubsub.RMQ, grpcClient *client.GrpcClient) *Notification {
	return &Notification{
		cfg:        cfg,
		log:        log,
		useCase:    useCase,
		rmq:        rmq,
		grpcClient: grpcClient,
	}
}

// RegisterConsumers ...
func (r *Notification) RegisterConsumers() {
	// it is a replay consumer of "courier.create"
	r.rmq.AddConsumer(
		"v1.notification.create", // consumerName
		"v1.notification",        // exchangeName
		"v1.notification.create", // queueName
		"v1.notification.create", // routingKey
		r.createNotificationListener,
	)
}
