package events

import (
	"GolandProjects/notification/config"
	"GolandProjects/notification/internal/controller/events/notification"
	"GolandProjects/notification/internal/usecase"
	"GolandProjects/notification/pkg/grpcserver/client"
	"GolandProjects/notification/pkg/logger"
	"GolandProjects/notification/pkg/pubsub"
	"context"
)

// PubSubServer ...
type PubSubServer struct {
	cfg        *config.Config
	log        *logger.Logger
	userCase   *usecase.UseCase
	RMQ        *pubsub.RMQ
	GrpcClient *client.GrpcClient
}

// New ...
func New(cfg *config.Config, log *logger.Logger, userCase *usecase.UseCase, grpc *client.GrpcClient) (*PubSubServer, error) {
	rmq, err := pubsub.NewRMQ(cfg.RMQ.URL, log)
	if err != nil {
		return nil, err
	}

	rmq.AddPublisher("v1.notification")

	return &PubSubServer{
		cfg:        cfg,
		log:        log,
		userCase:   userCase,
		RMQ:        rmq,
		GrpcClient: grpc,
	}, nil
}

// Run ...
func (r *PubSubServer) Run(ctx context.Context) {
	notificationService := notification.New(r.cfg, r.log, r.userCase, r.RMQ, r.GrpcClient)
	notificationService.RegisterConsumers()
	r.RMQ.RunConsumers(ctx)
}
