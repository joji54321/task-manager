package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const notificationQueueTimeout = 5 * time.Second

type NotificationQueue struct {
	client *goredis.Client
	key    string
}

func NewNotificationQueue(
	client *goredis.Client,
	keyPrefix string,
) *NotificationQueue {
	return &NotificationQueue{
		client: client,
		key:    strings.TrimRight(keyPrefix, ":") + ":notifications:queue",
	}
}

var _ repository.NotificationQueue = (*NotificationQueue)(nil)

func (q *NotificationQueue) Enqueue(
	ctx context.Context,
	notification models.Notification,
) error {
	data, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("encode notification: %w", err)
	}

	if err := q.client.RPush(ctx, q.key, data).Err(); err != nil {
		return fmt.Errorf("enqueue notification: %w", err)
	}

	return nil
}

func (q *NotificationQueue) Dequeue(
	ctx context.Context,
) (models.Notification, error) {
	result, err := q.client.BLPop(ctx, notificationQueueTimeout, q.key).Result()
	if err == goredis.Nil {
		return models.Notification{}, repository.ErrNotificationQueueEmpty
	}
	if err != nil {
		return models.Notification{}, fmt.Errorf("dequeue notification: %w", err)
	}
	if len(result) != 2 {
		return models.Notification{}, fmt.Errorf("dequeue notification: unexpected redis response")
	}

	var notification models.Notification
	if err := json.Unmarshal([]byte(result[1]), &notification); err != nil {
		return models.Notification{}, fmt.Errorf("decode notification: %w", err)
	}

	return notification, nil
}
