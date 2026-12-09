package service

import (
	"context"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/helper"
)

type NotificationService interface {
	Mine(ctx context.Context, userID int) ([]model.Notification, *helper.AppError)
}

type notificationService struct {
	notificationRepo repository.NotificationRepository
}

func NewNotificationService(
	notificationRepo repository.NotificationRepository,
) NotificationService {
	return &notificationService{
		notificationRepo: notificationRepo,
	}
}

func (s *notificationService) Mine(
	ctx context.Context,
	userID int,
) ([]model.Notification, *helper.AppError) {
	notifications, err := s.notificationRepo.FindByUser(ctx, userID)
	if err != nil {
		return nil, helper.ErrInternal("gagal mengambil notifikasi")
	}

	if notifications == nil {
		notifications = []model.Notification{}
	}

	return notifications, nil
}
