package notificationservice

import (
	"context"
	"errors"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"testing"
	"time"
)

func TestProcessorSendUsesSenderByChannel(t *testing.T) {
	sender := &fakeSender{}
	processor := NewProcessor(
		&fakeQueue{},
		map[models.NotificationChannel]Sender{
			models.NotificationChannelEmail: sender,
		},
		nil,
		time.Second,
	)

	notification := models.Notification{
		ID:      "notification-1",
		Channel: models.NotificationChannelEmail,
	}

	processor.send(context.Background(), notification)

	if len(sender.sent) != 1 {
		t.Fatalf("expected 1 sent notification, got %d", len(sender.sent))
	}
	if sender.sent[0].ID != notification.ID {
		t.Fatalf("expected notification id %q, got %q", notification.ID, sender.sent[0].ID)
	}
}

func TestProcessorSendIgnoresUnknownChannel(t *testing.T) {
	sender := &fakeSender{}
	processor := NewProcessor(
		&fakeQueue{},
		map[models.NotificationChannel]Sender{
			models.NotificationChannelEmail: sender,
		},
		nil,
		time.Second,
	)

	processor.send(context.Background(), models.Notification{
		ID:      "notification-1",
		Channel: models.NotificationChannel("telegram"),
	})

	if len(sender.sent) != 0 {
		t.Fatalf("expected 0 sent notifications, got %d", len(sender.sent))
	}
}

func TestProcessorSendHandlesSenderError(t *testing.T) {
	sender := &fakeSender{err: errors.New("smtp failed")}
	processor := NewProcessor(
		&fakeQueue{},
		map[models.NotificationChannel]Sender{
			models.NotificationChannelEmail: sender,
		},
		nil,
		time.Second,
	)

	processor.send(context.Background(), models.Notification{
		ID:      "notification-1",
		Channel: models.NotificationChannelEmail,
	})

	if len(sender.sent) != 1 {
		t.Fatalf("expected sender call, got %d", len(sender.sent))
	}
}

func TestProcessorRunDequeuesAndSends(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	queue := &fakeQueue{
		dequeueItems: []models.Notification{
			{
				ID:      "notification-1",
				Channel: models.NotificationChannelEmail,
			},
		},
	}
	sender := &fakeSender{afterSend: cancel}
	processor := NewProcessor(
		queue,
		map[models.NotificationChannel]Sender{
			models.NotificationChannelEmail: sender,
		},
		nil,
		time.Second,
	)

	done := make(chan struct{})
	go func() {
		defer close(done)
		processor.Run(ctx)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("processor did not stop")
	}

	if len(sender.sent) != 1 {
		t.Fatalf("expected 1 sent notification, got %d", len(sender.sent))
	}
}

func TestProcessorRunSkipsEmptyQueue(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	queue := &fakeQueue{dequeueErr: repository.ErrNotificationQueueEmpty}
	processor := NewProcessor(queue, nil, nil, 0)

	done := make(chan struct{})
	go func() {
		defer close(done)
		processor.Run(ctx)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("processor did not stop")
	}
}
