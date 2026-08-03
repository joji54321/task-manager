package notificationservice

import (
	"context"
	"errors"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/logger"
	"taskmanager/internal/repository"
	"time"
)

type Sender interface {
	Send(ctx context.Context, notification models.Notification) error
}

type Processor struct {
	queue       repository.NotificationQueue
	senders     map[models.NotificationChannel]Sender
	log         logger.Logger
	sendTimeout time.Duration
}

func NewProcessor(
	queue repository.NotificationQueue,
	senders map[models.NotificationChannel]Sender,
	log logger.Logger,
	sendTimeout time.Duration,
) *Processor {
	return &Processor{
		queue:       queue,
		senders:     senders,
		log:         log,
		sendTimeout: sendTimeout,
	}
}

func (p *Processor) Run(ctx context.Context) {
	const op = "notificationservice.Processor.Run"

	if p.log != nil {
		p.log.Info("notification processor started", "op", op)
	}

	for {
		select {
		case <-ctx.Done():
			if p.log != nil {
				p.log.Info("notification processor stopped", "op", op)
			}
			return
		default:
		}

		notification, err := p.queue.Dequeue(ctx)
		if errors.Is(err, repository.ErrNotificationQueueEmpty) {
			continue
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			if p.log != nil {
				p.log.Error("dequeue notification failed", "op", op, "error", err.Error())
			}
			time.Sleep(time.Second)
			continue
		}

		p.send(ctx, notification)
	}
}

func (p *Processor) send(
	ctx context.Context,
	notification models.Notification,
) {
	const op = "notificationservice.Processor.send"

	sender, ok := p.senders[notification.Channel]
	if !ok {
		if p.log != nil {
			p.log.Warn("notification sender not found", "op", op, "notification_id", notification.ID, "channel", notification.Channel)
		}
		return
	}

	sendCtx := ctx
	cancel := func() {}
	if p.sendTimeout > 0 {
		sendCtx, cancel = context.WithTimeout(ctx, p.sendTimeout)
	}
	defer cancel()

	if err := sender.Send(sendCtx, notification); err != nil {
		if p.log != nil {
			p.log.Error("send notification failed", "op", op, "notification_id", notification.ID, "channel", notification.Channel, "error", err.Error())
		}
		return
	}

	if p.log != nil {
		p.log.Info("notification sent", "op", op, "notification_id", notification.ID, "channel", notification.Channel)
	}
}
