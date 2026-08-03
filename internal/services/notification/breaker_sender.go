package notificationservice

import (
	"context"
	"errors"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/circuitbreaker"
	"taskmanager/internal/lib/logger"
)

type BreakerSender struct {
	sender  Sender
	breaker *circuitbreaker.Breaker
	log     logger.Logger
}

func NewBreakerSender(
	sender Sender,
	breaker *circuitbreaker.Breaker,
	log logger.Logger,
) *BreakerSender {
	return &BreakerSender{
		sender:  sender,
		breaker: breaker,
		log:     log,
	}
}

func (s *BreakerSender) Send(
	ctx context.Context,
	notification models.Notification,
) error {
	const op = "notificationservice.BreakerSender.Send"

	err := s.breaker.Execute(ctx, func(ctx context.Context) error {
		return s.sender.Send(ctx, notification)
	})
	if errors.Is(err, circuitbreaker.ErrOpen) && s.log != nil {
		s.log.Warn("notification circuit breaker is open", "op", op, "notification_id", notification.ID, "channel", notification.Channel)
	}

	return err
}
