package teamservice

import (
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
)

type CreateInput struct {
	UserID      uint64
	Name        string
	Description string
}

type GetInput struct {
	UserID uint64
	TeamID uint64
}

type ListByUserIDInput struct {
	UserID     uint64
	Pagination repository.Pagination
}

type InviteInput struct {
	ActorID uint64
	TeamID  uint64
	UserID  uint64
	Role    models.TeamRole
}

type ListMembersInput struct {
	UserID     uint64
	TeamID     uint64
	Pagination repository.Pagination
}
