package v1

import (
	"GolandProjects/notification/internal/usecase"
	"GolandProjects/notification/pkg/grpcserver/client"
	"GolandProjects/notification/pkg/logger"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// NewNotificationRoutes -.
func NewNotificationRoutes(apiV1Group fiber.Router, t *usecase.UseCase, l logger.Interface, grpcClient *client.GrpcClient) {
	r := &V1{t: t, l: l, v: validator.New(validator.WithRequiredStructEnabled()), grpcClient: grpcClient}

	notificationGroup := apiV1Group.Group("/notifications")

	{
		notificationGroup.Get("/", r.getListNotification)
		notificationGroup.Get("/:id", r.getNotification)
		notificationGroup.Post("/send/notify", r.sendNotification)
	}
}
