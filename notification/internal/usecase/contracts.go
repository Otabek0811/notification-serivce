// Package usecase implements application business logic. Each logic group in own file.
package usecase

import (
	"GolandProjects/notification/config"
	"GolandProjects/notification/internal/usecase/repo"
	"GolandProjects/notification/pkg/logger"
	"GolandProjects/notification/pkg/postgres"
)

//go:generate mockgen -source=interfaces.go -destination=./mocks_usecase_test.go -package=usecase_test

// UseCase -.
type UseCase struct {
	NotificationRepo NotificationRepoI
}

// New -.
func New(pg *postgres.Postgres, config *config.Config, logger *logger.Logger) *UseCase {
	return &UseCase{
		NotificationRepo: repo.NewNotificationRepo(pg, config, logger),
	}
}
