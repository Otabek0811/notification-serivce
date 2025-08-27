package notification

import (
	"GolandProjects/notification/internal/entity"
	"GolandProjects/notification/pkg/helper"
	"context"
	"encoding/json"
	"fmt"
	"github.com/appleboy/gorush/rpc/proto"
	"github.com/spf13/cast"
	"github.com/streadway/amqp"
	"net/http"
)

// createNotificationListener ...
func (r *Notification) createNotificationListener(delivery amqp.Delivery) (resp entity.SocketResponse) {

	fmt.Println("createNotificationListener")
	var (
		userId  string
		request *proto.NotificationRequest
	)

	userId = cast.ToString(delivery.Headers["user-id"])

	err := json.Unmarshal(delivery.Body, &request)
	resp, hasError := helper.HandleBadRequest("notification.create", "Error while unmarshalling", err)
	if hasError {
		r.log.Error("unmarshal error", err, request)
		return resp
	}

	res, err := r.useCase.NotificationRepo.Create(context.Background(), request, userId)
	resp, hasError = helper.HandleBadRequest("notification.create", "Error while string", err)
	if hasError {
		r.log.Error("storage error", err, request)
		return resp
	}

	fmt.Printf("%+v", request)

	if len(request.Tokens) > 0 {
		request.Topic = ""
	} else {
		if len(request.GetTopic()) == 0 {
			request.Topic = r.cfg.Gorush.GoRushDefaultTopic
		}
		request.Topic = "/topics/" + request.Topic
	}

	reply, err := r.grpcClient.GorushService().Send(context.TODO(), request)
	if err != nil {
		r.log.Error(err, "amqp_rpc - V1 - createNotification while connecting gorush")
	}

	if reply != nil {
		r.log.Info("Success:", reply.Success)
	} else {
		r.log.Error("Notification has not been sent")
	}

	resp = entity.SocketResponse{
		StatusCode: http.StatusOK,
		Data:       fmt.Sprintf("%s notification has been created", res),
		Action:     "notification.create",
	}

	r.log.Info("notification has been created", request)

	return resp
}
