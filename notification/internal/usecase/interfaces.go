// Package usecase implements application business logic. Each logic group in own file.
package usecase

import (
	"GolandProjects/notification/internal/entity"
	"context"
	"github.com/appleboy/gorush/rpc/proto"
)

//go:generate mockgen -source=interfaces.go -destination=./mocks_test.go -package=usecase_test

type (
	NotificationRepoI interface {
		Create(ctx context.Context, req *proto.NotificationRequest, userId string) (res entity.NotificationPK, err error)
		GetList(ctx context.Context, req entity.GetListFilter) (entity.GetListNotification, error)
		GetSingle(ctx context.Context, req entity.Id) (entity.Notification, error)
		Update(ctx context.Context, req entity.UpdateNotification) (res entity.NotificationPK, err error)
		UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error)
		Delete(ctx context.Context, req entity.NotificationPK) error
	}
)
