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

type TeamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) *TeamRepository {
	return &TeamRepository{
		db: db,
	}
}

var _ repository.TeamRepository = (*TeamRepository)(nil)

func (r *TeamRepository) Create(
	ctx context.Context,
	team models.Team,
) (models.Team, error) {
	if err := dbWithContext(ctx, r.db).
		Create(&team).
		Error; err != nil {
		return models.Team{}, fmt.Errorf(
			"create team: %w",
			err,
		)
	}

	return team, nil
}

func (r *TeamRepository) ListByUserID(
	ctx context.Context,
	userID uint64,
	pagination repository.Pagination,
) ([]models.Team, error) {
	pagination = pagination.Normalize()

	var teams []models.Team

	err := dbWithContext(ctx, r.db).
		Model(&models.Team{}).
		Joins(`
			JOIN team_members tm
				ON tm.team_id = teams.id
		`).
		Where("tm.user_id = ?", userID).
		Order("teams.id DESC").
		Limit(pagination.Limit).
		Offset(pagination.Offset).
		Find(&teams).
		Error

	if err != nil {
		return nil, fmt.Errorf(
			"list user teams: %w",
			err,
		)
	}

	return teams, nil
}

func (r *TeamRepository) GetByID(
	ctx context.Context,
	teamID uint64,
) (models.Team, error) {
	var team models.Team

	err := dbWithContext(ctx, r.db).
		First(&team, teamID).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Team{}, storage.ErrNotFound
	}

	if err != nil {
		return models.Team{}, fmt.Errorf(
			"get team by id: %w",
			err,
		)
	}

	return team, nil
}
