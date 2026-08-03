package repository

import (
	"context"
	"errors"
	"taskmanager/internal/domain/models"
)

var ErrNotificationQueueEmpty = errors.New("notification queue is empty")

type NotificationQueue interface {
	Enqueue(ctx context.Context, notification models.Notification) error
	Dequeue(ctx context.Context) (models.Notification, error)
}
