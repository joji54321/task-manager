package notificationservice

import (
	"context"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/logger"
	"taskmanager/internal/repository"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	queue repository.NotificationQueue
	log   logger.Logger
}

func New(
	queue repository.NotificationQueue,
	log logger.Logger,
) *Service {
	return &Service{
		queue: queue,
		log:   log,
	}
}

func (s *Service) SendTeamInvite(
	ctx context.Context,
	email string,
	teamName string,
) error {
	op := "notificationservice.SendTeamInvite"
	s.logDebug(op, "email", email, "team_name", teamName)

	notification := models.Notification{
		ID:        uuid.NewString(),
		Channel:   models.NotificationChannelEmail,
		Type:      models.NotificationTypeTeamInvite,
		To:        email,
		Subject:   "Team invitation",
		Body:      fmt.Sprintf("You have been invited to team %q.", teamName),
		CreatedAt: time.Now().UTC(),
	}

	if err := s.queue.Enqueue(ctx, notification); err != nil {
		return fmt.Errorf("enqueue team invite notification: %w", err)
	}

	s.logInfo(op, "notification_id", notification.ID, "channel", notification.Channel)

	return nil
}

func (s *Service) logInfo(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Info("operation completed", append([]any{"op", op}, args...)...)
}

func (s *Service) logDebug(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Debug("operation input", append([]any{"op", op}, args...)...)
}
