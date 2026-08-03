package mysql

import (
	"context"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"

	"gorm.io/gorm"
)

type ReportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{
		db: db,
	}
}

var _ repository.ReportRepository = (*ReportRepository)(nil)

func (r *ReportRepository) GetTeamStats(
	ctx context.Context,
) ([]models.TeamStats, error) {
	const query = `
		SELECT
			t.id AS team_id,
			t.name AS team_name,
			COUNT(DISTINCT tm.user_id) AS members_count,
			COUNT(DISTINCT tasks.id) AS done_tasks_last_7d
		FROM teams t
		LEFT JOIN team_members tm
			ON tm.team_id = t.id
		LEFT JOIN tasks
			ON tasks.team_id = t.id
			AND tasks.status = 'done'
			AND tasks.completed_at >= NOW() - INTERVAL 7 DAY
		GROUP BY
			t.id,
			t.name
		ORDER BY t.id
	`

	var result []models.TeamStats

	if err := dbWithContext(ctx, r.db).
		Raw(query).
		Scan(&result).
		Error; err != nil {
		return nil, fmt.Errorf(
			"get team stats: %w",
			err,
		)
	}

	return result, nil
}

func (r *ReportRepository) GetTopTaskCreatorsByTeam(
	ctx context.Context,
) ([]models.TeamTopCreator, error) {
	const query = `
		SELECT
			ranked.team_id,
			ranked.team_name,
			ranked.user_id,
			ranked.username,
			ranked.created_tasks,
			ranked.position
		FROM (
			SELECT
				t.id AS team_id,
				t.name AS team_name,
				u.id AS user_id,
				u.username AS username,
				COUNT(tasks.id) AS created_tasks,
				DENSE_RANK() OVER (
					PARTITION BY t.id
					ORDER BY COUNT(tasks.id) DESC
				) AS position
			FROM teams t
			JOIN tasks
				ON tasks.team_id = t.id
				AND tasks.created_at >= DATE_SUB(NOW(), INTERVAL 1 MONTH)
			JOIN users u
				ON u.id = tasks.created_by
			GROUP BY
				t.id,
				t.name,
				u.id,
				u.username
		) ranked
		WHERE ranked.position <= 3
		ORDER BY
			ranked.team_id,
			ranked.position,
			ranked.user_id
	`

	var result []models.TeamTopCreator

	if err := dbWithContext(ctx, r.db).
		Raw(query).
		Scan(&result).
		Error; err != nil {
		return nil, fmt.Errorf(
			"get top task creators by team: %w",
			err,
		)
	}

	return result, nil
}

func (r *ReportRepository) FindTasksWithInvalidAssignees(
	ctx context.Context,
) ([]models.InvalidAssigneeTask, error) {
	const query = `
		SELECT
			tasks.id AS task_id,
			tasks.team_id,
			tasks.title,
			tasks.assignee_id
		FROM tasks
		LEFT JOIN team_members tm
			ON tm.team_id = tasks.team_id
			AND tm.user_id = tasks.assignee_id
		WHERE
			tasks.assignee_id IS NOT NULL
			AND tm.user_id IS NULL
		ORDER BY tasks.id
	`

	var result []models.InvalidAssigneeTask

	if err := dbWithContext(ctx, r.db).
		Raw(query).
		Scan(&result).
		Error; err != nil {
		return nil, fmt.Errorf(
			"find tasks with invalid assignees: %w",
			err,
		)
	}

	return result, nil
}
