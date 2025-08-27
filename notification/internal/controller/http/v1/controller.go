package v1

import (
	"GolandProjects/notification/internal/usecase"
	"GolandProjects/notification/pkg/grpcserver/client"
	"GolandProjects/notification/pkg/logger"
	"GolandProjects/notification/pkg/pubsub"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// V1 -.
type V1 struct {
	t          *usecase.UseCase
	l          logger.Interface
	v          *validator.Validate
	grpcClient *client.GrpcClient
	rmq        *pubsub.RMQ
}

func (r *V1) HandleSuccessResponse(ctx *fiber.Ctx, code int, success bool, data interface{}) error {
	return ctx.Status(code).JSON(fiber.Map{
		"success": success,
		"data":    data,
	})
}

func (r *V1) HandleErrorResponse(ctx *fiber.Ctx, code int, msg string, err error) error {
	return ctx.Status(code).JSON(fiber.Map{
		"success": false,
		"message": msg,
		"error":   err,
	})
}
