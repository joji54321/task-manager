package models

import "time"

type NotificationChannel string

const (
	NotificationChannelEmail NotificationChannel = "email"
)

type NotificationType string

const (
	NotificationTypeTeamInvite NotificationType = "team_invite"
)

type Notification struct {
	ID        string              `json:"id"`
	Channel   NotificationChannel `json:"channel"`
	Type      NotificationType    `json:"type"`
	To        string              `json:"to"`
	Subject   string              `json:"subject"`
	Body      string              `json:"body"`
	CreatedAt time.Time           `json:"created_at"`
}
