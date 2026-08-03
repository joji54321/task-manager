package repository

import (
	"context"
	"taskmanager/internal/domain/models"
)

type TeamRepository interface {
	Create(
		ctx context.Context,
		team models.Team,
	) (models.Team, error)

	GetByID(
		ctx context.Context,
		teamID uint64,
	) (models.Team, error)

	ListByUserID(
		ctx context.Context,
		userID uint64,
		pagination Pagination,
	) ([]models.Team, error)
}

type TeamMemberRepository interface {
	AddMember(
		ctx context.Context,
		member models.TeamMember,
	) (models.TeamMember, error)

	GetMember(
		ctx context.Context,
		teamID uint64,
		userID uint64,
	) (models.TeamMember, error)

	ListMembers(
		ctx context.Context,
		teamID uint64,
		pagination Pagination,
	) ([]models.TeamMember, error)
}
