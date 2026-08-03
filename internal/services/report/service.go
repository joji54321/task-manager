package reportservice

import (
	"context"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/logger"
	"taskmanager/internal/repository"
)

type ReportService struct {
	reports repository.ReportRepository
	log     logger.Logger
}

func New(
	reports repository.ReportRepository,
	log logger.Logger,
) *ReportService {
	return &ReportService{
		reports: reports,
		log:     log,
	}
}

func (s *ReportService) GetTeamStats(
	ctx context.Context,
) ([]models.TeamStats, error) {
	op := "reportservice.GetTeamStats"
	s.logDebug(op)

	stats, err := s.reports.GetTeamStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("get team stats: %w", err)
	}

	return stats, nil
}

func (s *ReportService) GetTopTaskCreatorsByTeam(
	ctx context.Context,
) ([]models.TeamTopCreator, error) {
	op := "reportservice.GetTopTaskCreatorsByTeam"
	s.logDebug(op)

	creators, err := s.reports.GetTopTaskCreatorsByTeam(ctx)
	if err != nil {
		return nil, fmt.Errorf("get top task creators by team: %w", err)
	}

	return creators, nil
}

func (s *ReportService) FindTasksWithInvalidAssignees(
	ctx context.Context,
) ([]models.InvalidAssigneeTask, error) {
	op := "reportservice.FindTasksWithInvalidAssignees"
	s.logDebug(op)

	tasks, err := s.reports.FindTasksWithInvalidAssignees(ctx)
	if err != nil {
		return nil, fmt.Errorf("find tasks with invalid assignees: %w", err)
	}

	return tasks, nil
}

func (s *ReportService) logInfo(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Info("operation started", append([]any{"op", op}, args...)...)
}

func (s *ReportService) logDebug(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Debug("operation input", append([]any{"op", op}, args...)...)
}
