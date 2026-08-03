package email

import (
	"context"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/logger"
)

type MockSender struct {
	log logger.Logger
}

func NewMockSender(log logger.Logger) *MockSender {
	return &MockSender{
		log: log,
	}
}

func (s *MockSender) Send(
	ctx context.Context,
	notification models.Notification,
) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if s.log != nil {
		s.log.Info(
			"mock email sent",
			"notification_id", notification.ID,
			"to", notification.To,
			"subject", notification.Subject,
		)
	}

	return nil
}
