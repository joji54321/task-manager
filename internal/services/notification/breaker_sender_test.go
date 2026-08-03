package notificationservice

import (
	"context"
	"errors"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/circuitbreaker"
	"testing"
	"time"
)

func TestBreakerSenderSendsWhenClosed(t *testing.T) {
	sender := &fakeSender{}
	breakerSender := NewBreakerSender(
		sender,
		circuitbreaker.New(1, time.Minute),
		nil,
	)

	err := breakerSender.Send(context.Background(), models.Notification{
		ID:      "notification-1",
		Channel: models.NotificationChannelEmail,
	})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("expected 1 sent notification, got %d", len(sender.sent))
	}
}

func TestBreakerSenderOpensAfterFailure(t *testing.T) {
	expectedErr := errors.New("smtp failed")
	sender := &fakeSender{err: expectedErr}
	breakerSender := NewBreakerSender(
		sender,
		circuitbreaker.New(1, time.Minute),
		nil,
	)

	notification := models.Notification{
		ID:      "notification-1",
		Channel: models.NotificationChannelEmail,
	}

	err := breakerSender.Send(context.Background(), notification)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected sender error, got %v", err)
	}

	err = breakerSender.Send(context.Background(), notification)
	if !errors.Is(err, circuitbreaker.ErrOpen) {
		t.Fatalf("expected ErrOpen, got %v", err)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("expected sender to be called once, got %d", len(sender.sent))
	}
}

type fakeQueue struct {
	enqueued     []models.Notification
	enqueueErr   error
	dequeueItems []models.Notification
	dequeueErr   error
}

func (q *fakeQueue) Enqueue(
	ctx context.Context,
	notification models.Notification,
) error {
	if q.enqueueErr != nil {
		return q.enqueueErr
	}

	q.enqueued = append(q.enqueued, notification)
	return nil
}

func (q *fakeQueue) Dequeue(
	ctx context.Context,
) (models.Notification, error) {
	if len(q.dequeueItems) > 0 {
		notification := q.dequeueItems[0]
		q.dequeueItems = q.dequeueItems[1:]
		return notification, nil
	}
	if q.dequeueErr != nil {
		return models.Notification{}, q.dequeueErr
	}

	<-ctx.Done()
	return models.Notification{}, ctx.Err()
}

type fakeSender struct {
	sent      []models.Notification
	err       error
	afterSend func()
}

func (s *fakeSender) Send(
	ctx context.Context,
	notification models.Notification,
) error {
	s.sent = append(s.sent, notification)
	if s.afterSend != nil {
		s.afterSend()
	}

	return s.err
}
