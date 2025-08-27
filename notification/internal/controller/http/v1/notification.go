package v1

import (
	"GolandProjects/notification/internal/entity"
	"context"
	"encoding/json"
	"github.com/appleboy/gorush/rpc/proto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func (r *V1) getNotification(ctx *fiber.Ctx) error {
	var (
		req entity.Id
	)

	req.ID = ctx.Params("id")

	res, err := r.t.NotificationRepo.GetSingle(ctx.UserContext(), req)
	if err != nil {
		r.l.Error(err, "http - v1 - getNotification")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "database problems", err)
	}

	return r.HandleSuccessResponse(ctx, http.StatusOK, true, res)

}

func (r *V1) getListNotification(ctx *fiber.Ctx) error {
	res, err := r.t.NotificationRepo.GetList(ctx.UserContext(), entity.GetListFilter{})
	if err != nil {
		r.l.Error(err, "http - v1 - getListNotification")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "database problems", err)
	}

	return r.HandleSuccessResponse(ctx, http.StatusOK, true, res)
}

func (r *V1) sendNotification(ctx *fiber.Ctx) error {

	var (
		request *proto.NotificationRequest
	)

	err := json.Unmarshal(ctx.Body(), &request)
	if err != nil {
		r.l.Error(err, "http - v1 - sendNotification")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}

	reply, err := r.grpcClient.GorushService().Send(context.TODO(), request)
	if err != nil {
		r.l.Error(err, "amqp_rpc - V1 - createNotification while connecting gorush")

	}

	if reply != nil {
		r.l.Info("Success: ", reply.Success)

		return r.HandleSuccessResponse(ctx, http.StatusOK, true, "success")
	} else {
		r.l.Error("Notification has not been sent")

		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "error", err)
	}

}
