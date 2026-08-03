package mysql

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"taskmanager/internal/storage"

	"gorm.io/gorm"
)

type TeamMemberRepository struct {
	db *gorm.DB
}

func NewTeamMemberRepository(db *gorm.DB) *TeamMemberRepository {
	return &TeamMemberRepository{
		db: db,
	}
}

var _ repository.TeamMemberRepository = (*TeamMemberRepository)(nil)

func (r *TeamMemberRepository) AddMember(
	ctx context.Context,
	member models.TeamMember,
) (models.TeamMember, error) {
	if err := dbWithContext(ctx, r.db).
		Create(&member).
		Error; err != nil {
		return models.TeamMember{}, fmt.Errorf(
			"add team member: %w",
			err,
		)
	}

	return member, nil
}

func (r *TeamMemberRepository) GetMember(
	ctx context.Context,
	teamID uint64,
	userID uint64,
) (models.TeamMember, error) {
	var member models.TeamMember

	err := dbWithContext(ctx, r.db).
		Where(
			"team_id = ? AND user_id = ?",
			teamID,
			userID,
		).
		First(&member).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.TeamMember{}, storage.ErrNotFound
	}

	if err != nil {
		return models.TeamMember{}, fmt.Errorf(
			"get team member: %w",
			err,
		)
	}

	return member, nil
}

func (r *TeamMemberRepository) ListMembers(
	ctx context.Context,
	teamID uint64,
	pagination repository.Pagination,
) ([]models.TeamMember, error) {
	pagination = pagination.Normalize()

	var members []models.TeamMember

	err := dbWithContext(ctx, r.db).
		Where("team_id = ?", teamID).
		Order("created_at ASC").
		Limit(pagination.Limit).
		Offset(pagination.Offset).
		Find(&members).
		Error

	if err != nil {
		return nil, fmt.Errorf(
			"list team members: %w",
			err,
		)
	}

	return members, nil
}
