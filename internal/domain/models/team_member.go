package models

import "time"

type TeamRole string

const (
	RoleOwner  TeamRole = "owner"
	RoleAdmin  TeamRole = "admin"
	RoleMember TeamRole = "member"
)

type TeamMember struct {
	TeamID    uint64    `gorm:"column:team_id;primaryKey"`
	UserID    uint64    `gorm:"column:user_id;primaryKey"`
	Role      TeamRole  `gorm:"column:role"`
	InvitedBy *uint64   `gorm:"column:invited_by"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (TeamMember) TableName() string {
	return "team_members"
}

func (m TeamMember) Validate() error {
	if m.TeamID == 0 {
		return ErrInvalidTeamID
	}

	if m.UserID == 0 {
		return ErrInvalidUserID
	}

	if m.InvitedBy != nil && *m.InvitedBy == 0 {
		return ErrInvalidUserID
	}

	switch m.Role {
	case RoleOwner, RoleAdmin, RoleMember:
		return nil
	default:
		return ErrInvalidTeamRole
	}
}
