package repo

import (
	"GolandProjects/notification/config"
	"GolandProjects/notification/internal/entity"
	"GolandProjects/notification/pkg/logger"
	"GolandProjects/notification/pkg/postgres"
	"context"
	"fmt"
	"github.com/appleboy/gorush/rpc/proto"
	"github.com/google/uuid"
	"strings"
	"time"
)

type NotificationRepo struct {
	pg     *postgres.Postgres
	config *config.Config
	logger *logger.Logger
}

// NewNotificationRepo -.
func NewNotificationRepo(pg *postgres.Postgres, config *config.Config, logger *logger.Logger) *NotificationRepo {
	return &NotificationRepo{
		pg:     pg,
		config: config,
		logger: logger,
	}
}
func (r *NotificationRepo) Create(ctx context.Context, req *proto.NotificationRequest, userId string) (res entity.NotificationPK, err error) {
	guid := uuid.NewString()
	query, args, err := r.pg.Builder.Insert("notifications").
		Columns(`guid,user_id, title, body, fcm_tokens`).
		Values(guid, userId, req.Title, req.Message, strings.Join(req.Tokens, ",")).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}
	return entity.NotificationPK{
		ID: guid,
	}, nil
}

func (r *NotificationRepo) GetList(ctx context.Context, req entity.GetListFilter) (entity.GetListNotification, error) {
	var (
		response             = entity.GetListNotification{}
		createdAt, updatedAt time.Time
	)

	queryBuilder := r.pg.Builder.
		Select(`
				guid, 
				user_id, 
				title, 
				body,
				status, 
				created_at, 
				updated_at `,
		).From("notifications")

	queryBuilder, where := PrepareGetListQuery(queryBuilder, req)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return response, err
	}

	rows, err := r.pg.Pool.Query(ctx, query, args...)
	if err != nil {
		return response, err
	}
	defer rows.Close()

	for rows.Next() {
		var item entity.Notification
		err = rows.Scan(&item.ID, &item.UserID, &item.Title, &item.Body, &item.Status, &createdAt, &updatedAt)
		if err != nil {
			return response, err
		}

		item.CreatedAt = createdAt.Format(time.RFC3339)
		item.UpdatedAt = updatedAt.Format(time.RFC3339)

		response.Notifications = append(response.Notifications, item)
	}

	countQuery, args, err := r.pg.Builder.Select("COUNT(1)").From("notifications").Where(where).ToSql()
	if err != nil {
		return response, err
	}

	err = r.pg.Pool.QueryRow(ctx, countQuery, args...).Scan(&response.Count)
	if err != nil {
		return response, err
	}

	return response, nil
}

func (r *NotificationRepo) GetSingle(ctx context.Context, req entity.Id) (entity.Notification, error) {
	response := entity.Notification{}
	var (
		createdAt, updatedAt time.Time
	)

	queryBuilder := r.pg.Builder.
		Select(`guid, user_id, title, body, fcm_tokens, created_at, updated_at`).
		From("notifications")

	switch {
	case req.ID != "":
		queryBuilder = queryBuilder.Where("guid = ?", req.ID)
	case req.Slug != "":
		queryBuilder = queryBuilder.Where("slug = ?", req.Slug)
	default:
		return entity.Notification{}, fmt.Errorf("GetSingle - invalid request")
	}

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return entity.Notification{}, err
	}

	err = r.pg.Pool.QueryRow(ctx, query, args...).
		Scan(&response.ID, &response.UserID, &response.Title, &response.Body, &response.FcmTokens, &createdAt, &updatedAt)
	if err != nil {
		return entity.Notification{}, err
	}

	response.CreatedAt = createdAt.Format(time.RFC3339)
	response.UpdatedAt = updatedAt.Format(time.RFC3339)

	return response, nil
}

func (r *NotificationRepo) Update(ctx context.Context, req entity.UpdateNotification) (res entity.NotificationPK, err error) {
	mp := map[string]interface{}{
		"guid":       req.ID,
		"title":      req.Title,
		"body":       req.Body,
		"status":     req.Status,
		"updated_at": "now()",
	}

	query, args, err := r.pg.Builder.Update("notifications").SetMap(mp).Where("guid = ?", req.ID).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}

	return entity.NotificationPK{
		ID: req.ID,
	}, nil
}

func (r *NotificationRepo) Delete(ctx context.Context, req entity.NotificationPK) error {
	query, args, err := r.pg.Builder.Delete("notifications").Where("guid = ?", req.ID).ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *NotificationRepo) UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error) {
	mp := map[string]interface{}{}
	response := entity.RowsEffected{}

	for _, item := range req.Items {
		mp[item.Column] = item.Value
	}

	query, args, err := r.pg.Builder.Update("notifications").SetMap(mp).Where(PrepareFilter(req.Filter)).ToSql()
	if err != nil {
		return response, err
	}

	n, err := r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return response, err
	}

	response.RowsEffected = int(n.RowsAffected())

	return response, nil
}
