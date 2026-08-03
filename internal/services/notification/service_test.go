package notificationservice

import (
	"context"
	"errors"
	"strings"
	"taskmanager/internal/domain/models"
	"testing"
)

func TestSendTeamInviteEnqueuesNotification(t *testing.T) {
	queue := &fakeQueue{}
	service := New(queue, nil)

	err := service.SendTeamInvite(context.Background(), "ivan@example.com", "Backend")
	if err != nil {
		t.Fatalf("send team invite: %v", err)
	}

	if len(queue.enqueued) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(queue.enqueued))
	}

	notification := queue.enqueued[0]
	if notification.ID == "" {
		t.Fatal("expected notification id")
	}
	if notification.Channel != models.NotificationChannelEmail {
		t.Fatalf("expected channel %q, got %q", models.NotificationChannelEmail, notification.Channel)
	}
	if notification.Type != models.NotificationTypeTeamInvite {
		t.Fatalf("expected type %q, got %q", models.NotificationTypeTeamInvite, notification.Type)
	}
	if notification.To != "ivan@example.com" {
		t.Fatalf("expected to %q, got %q", "ivan@example.com", notification.To)
	}
	if notification.Subject == "" {
		t.Fatal("expected subject")
	}
	if !strings.Contains(notification.Body, "Backend") {
		t.Fatalf("expected body to contain team name, got %q", notification.Body)
	}
	if notification.CreatedAt.IsZero() {
		t.Fatal("expected created at")
	}
}

func TestSendTeamInviteReturnsQueueError(t *testing.T) {
	expectedErr := errors.New("redis failed")
	queue := &fakeQueue{enqueueErr: expectedErr}
	service := New(queue, nil)

	err := service.SendTeamInvite(context.Background(), "ivan@example.com", "Backend")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "enqueue team invite notification") {
		t.Fatalf("unexpected error: %v", err)
	}
}
