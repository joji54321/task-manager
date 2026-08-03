package taskservice

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/logger"
	"taskmanager/internal/repository"
	"taskmanager/internal/storage"
	"time"
)

var ErrForbidden = errors.New("forbidden")

type TaskService struct {
	tasks    repository.TaskRepository
	history  repository.TaskHistoryRepository
	comments repository.TaskCommentRepository
	members  repository.TeamMemberRepository
	cache    repository.TaskCache
	tx       repository.TransactionManager
	log      logger.Logger
}

func New(
	tasks repository.TaskRepository,
	history repository.TaskHistoryRepository,
	comments repository.TaskCommentRepository,
	members repository.TeamMemberRepository,
	cache repository.TaskCache,
	tx repository.TransactionManager,
	log logger.Logger,
) *TaskService {
	return &TaskService{
		tasks:    tasks,
		history:  history,
		comments: comments,
		members:  members,
		cache:    cache,
		tx:       tx,
		log:      log,
	}
}

func (s *TaskService) Create(
	ctx context.Context,
	in CreateInput,
) (models.Task, error) {
	op := "taskservice.Create"
	s.logDebug(op, "user_id", in.UserID, "team_id", in.TeamID, "title", in.Title, "status", in.Status, "priority", in.Priority, "assignee_id", in.AssigneeID)

	status := in.Status
	if status == "" {
		status = models.TaskStatusTodo
	}
	priority := in.Priority
	if priority == "" {
		priority = models.TaskPriorityMedium
	}

	if _, err := s.requireMember(ctx, in.TeamID, in.UserID); err != nil {
		return models.Task{}, err
	}
	if err := s.requireAssigneeMember(ctx, in.TeamID, in.AssigneeID); err != nil {
		return models.Task{}, err
	}

	task := models.Task{
		TeamID:      in.TeamID,
		Title:       strings.TrimSpace(in.Title),
		Description: strings.TrimSpace(in.Description),
		Status:      status,
		Priority:    priority,
		AssigneeID:  in.AssigneeID,
		CreatedBy:   in.UserID,
		DueAt:       in.DueAt,
	}
	if task.Status == models.TaskStatusDone {
		now := time.Now()
		task.CompletedAt = &now
	}

	if err := task.Validate(); err != nil {
		return models.Task{}, err
	}

	var created models.Task
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.tasks.Create(txCtx, task)
		if err != nil {
			return fmt.Errorf("create task: %w", err)
		}

		history := models.TaskHistory{
			TaskID:    created.ID,
			ChangedBy: in.UserID,
			FieldName: "created",
		}
		if _, err := s.history.CreateHistory(txCtx, history); err != nil {
			return fmt.Errorf("create task history: %w", err)
		}

		return nil
	})
	if err != nil {
		return models.Task{}, err
	}

	s.invalidateTeamTasks(ctx, created.TeamID)

	return created, nil
}

func (s *TaskService) Get(
	ctx context.Context,
	in GetInput,
) (models.Task, error) {
	op := "taskservice.Get"
	s.logDebug(op, "user_id", in.UserID, "task_id", in.TaskID)

	task, err := s.tasks.GetByID(ctx, in.TaskID)
	if err != nil {
		return models.Task{}, fmt.Errorf("get task: %w", err)
	}

	if _, err := s.requireMember(ctx, task.TeamID, in.UserID); err != nil {
		return models.Task{}, err
	}

	return task, nil
}

func (s *TaskService) List(
	ctx context.Context,
	in ListInput,
) ([]models.Task, error) {
	op := "taskservice.List"
	s.logDebug(op, "user_id", in.UserID, "team_id", in.TeamID, "status", in.Status, "assignee_id", in.AssigneeID, "limit", in.Pagination.Limit, "offset", in.Pagination.Offset)

	if _, err := s.requireMember(ctx, in.TeamID, in.UserID); err != nil {
		return nil, err
	}

	if s.cache != nil {
		tasks, ok, err := s.cache.GetTeamTasks(ctx, in.TeamID, in.Status, in.AssigneeID, in.Pagination)
		if err == nil && ok {
			s.logDebug(op, "cache", "hit", "tasks_count", len(tasks))
			return tasks, nil
		}
		if err != nil {
			s.logDebug(op, "cache", "error", "error", err.Error())
		} else {
			s.logDebug(op, "cache", "miss")
		}
	}

	tasks, err := s.tasks.List(ctx, in.TeamID, in.Status, in.AssigneeID, in.Pagination)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	if s.cache != nil {
		_ = s.cache.SetTeamTasks(ctx, in.TeamID, in.Status, in.AssigneeID, in.Pagination, tasks)
		s.logDebug(op, "cache", "set", "tasks_count", len(tasks))
	}

	return tasks, nil
}

func (s *TaskService) Update(
	ctx context.Context,
	in UpdateInput,
) (models.Task, error) {
	op := "taskservice.Update"
	s.logDebug(op, "user_id", in.UserID, "task_id", in.TaskID, "status", in.Status, "priority", in.Priority, "assignee_id", in.AssigneeID)

	existing, err := s.tasks.GetByID(ctx, in.TaskID)
	if err != nil {
		return models.Task{}, fmt.Errorf("get task: %w", err)
	}

	member, err := s.requireMember(ctx, existing.TeamID, in.UserID)
	if err != nil {
		return models.Task{}, err
	}
	if !canUpdate(member.Role, existing, in.UserID) {
		return models.Task{}, ErrForbidden
	}
	if err := s.requireAssigneeMember(ctx, existing.TeamID, in.AssigneeID); err != nil {
		return models.Task{}, err
	}

	updated := existing
	updated.Title = strings.TrimSpace(in.Title)
	updated.Description = strings.TrimSpace(in.Description)
	updated.Status = in.Status
	updated.Priority = in.Priority
	updated.AssigneeID = in.AssigneeID
	updated.DueAt = in.DueAt

	now := time.Now()
	if updated.Status == models.TaskStatusDone && updated.CompletedAt == nil {
		updated.CompletedAt = &now
	}
	if updated.Status != models.TaskStatusDone {
		updated.CompletedAt = nil
	}
	updated.UpdatedAt = now

	if err := updated.Validate(); err != nil {
		return models.Task{}, err
	}

	history := buildHistory(existing, updated, in.UserID)

	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		updated, err = s.tasks.Update(txCtx, updated)
		if err != nil {
			return fmt.Errorf("update task: %w", err)
		}

		for _, item := range history {
			if _, err := s.history.CreateHistory(txCtx, item); err != nil {
				return fmt.Errorf("create task history: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return models.Task{}, err
	}

	s.invalidateTeamTasks(ctx, updated.TeamID)

	return updated, nil
}

func (s *TaskService) ListHistory(
	ctx context.Context,
	in ListHistoryInput,
) ([]models.TaskHistory, error) {
	op := "taskservice.ListHistory"
	s.logDebug(op, "user_id", in.UserID, "task_id", in.TaskID, "limit", in.Pagination.Limit, "offset", in.Pagination.Offset)

	task, err := s.tasks.GetByID(ctx, in.TaskID)
	if err != nil {
		return nil, fmt.Errorf("get task: %w", err)
	}

	if _, err := s.requireMember(ctx, task.TeamID, in.UserID); err != nil {
		return nil, err
	}

	history, err := s.history.ListHistory(ctx, in.TaskID, in.Pagination)
	if err != nil {
		return nil, fmt.Errorf("list task history: %w", err)
	}

	return history, nil
}

func (s *TaskService) AddComment(
	ctx context.Context,
	in AddCommentInput,
) (models.TaskComment, error) {
	op := "taskservice.AddComment"
	s.logDebug(op, "user_id", in.UserID, "task_id", in.TaskID)

	task, err := s.tasks.GetByID(ctx, in.TaskID)
	if err != nil {
		return models.TaskComment{}, fmt.Errorf("get task: %w", err)
	}

	if _, err := s.requireMember(ctx, task.TeamID, in.UserID); err != nil {
		return models.TaskComment{}, err
	}

	comment := models.TaskComment{
		TaskID: in.TaskID,
		UserID: in.UserID,
		Body:   strings.TrimSpace(in.Body),
	}
	if err := comment.Validate(); err != nil {
		return models.TaskComment{}, err
	}

	created, err := s.comments.CreateComment(ctx, comment)
	if err != nil {
		return models.TaskComment{}, fmt.Errorf("create task comment: %w", err)
	}

	return created, nil
}

func (s *TaskService) ListComments(
	ctx context.Context,
	in ListCommentsInput,
) ([]models.TaskComment, error) {
	op := "taskservice.ListComments"
	s.logDebug(op, "user_id", in.UserID, "task_id", in.TaskID, "limit", in.Pagination.Limit, "offset", in.Pagination.Offset)

	task, err := s.tasks.GetByID(ctx, in.TaskID)
	if err != nil {
		return nil, fmt.Errorf("get task: %w", err)
	}

	if _, err := s.requireMember(ctx, task.TeamID, in.UserID); err != nil {
		return nil, err
	}

	comments, err := s.comments.ListComments(ctx, in.TaskID, in.Pagination)
	if err != nil {
		return nil, fmt.Errorf("list task comments: %w", err)
	}

	return comments, nil
}

func (s *TaskService) requireMember(
	ctx context.Context,
	teamID uint64,
	userID uint64,
) (models.TeamMember, error) {
	op := "taskservice.requireMember"
	s.logDebug(op, "team_id", teamID, "user_id", userID)

	member, err := s.members.GetMember(ctx, teamID, userID)
	if errors.Is(err, storage.ErrNotFound) {
		return models.TeamMember{}, ErrForbidden
	}
	if err != nil {
		return models.TeamMember{}, fmt.Errorf("get team member: %w", err)
	}

	return member, nil
}

func (s *TaskService) invalidateTeamTasks(ctx context.Context, teamID uint64) {
	op := "taskservice.invalidateTeamTasks"
	s.logDebug(op, "team_id", teamID)

	if s.cache == nil {
		return
	}

	_ = s.cache.InvalidateTeamTasks(ctx, teamID)
}

func (s *TaskService) requireAssigneeMember(
	ctx context.Context,
	teamID uint64,
	assigneeID *uint64,
) error {
	op := "taskservice.requireAssigneeMember"
	s.logDebug(op, "team_id", teamID, "assignee_id", assigneeID)

	if assigneeID == nil {
		return nil
	}

	if _, err := s.requireMember(ctx, teamID, *assigneeID); err != nil {
		return fmt.Errorf("assignee is not a team member: %w", err)
	}

	return nil
}

func canUpdate(
	role models.TeamRole,
	task models.Task,
	userID uint64,
) bool {
	if role == models.RoleOwner || role == models.RoleAdmin {
		return true
	}
	if task.CreatedBy == userID {
		return true
	}

	return task.AssigneeID != nil && *task.AssigneeID == userID
}

func buildHistory(
	oldTask models.Task,
	newTask models.Task,
	changedBy uint64,
) []models.TaskHistory {
	var history []models.TaskHistory

	add := func(field string, oldValue, newValue *string) {
		history = append(history, models.TaskHistory{
			TaskID:    oldTask.ID,
			ChangedBy: changedBy,
			FieldName: field,
			OldValue:  oldValue,
			NewValue:  newValue,
		})
	}

	if oldTask.Title != newTask.Title {
		add("title", stringPtr(oldTask.Title), stringPtr(newTask.Title))
	}
	if oldTask.Description != newTask.Description {
		add("description", stringPtr(oldTask.Description), stringPtr(newTask.Description))
	}
	if oldTask.Status != newTask.Status {
		add("status", stringPtr(string(oldTask.Status)), stringPtr(string(newTask.Status)))
	}
	if oldTask.Priority != newTask.Priority {
		add("priority", stringPtr(string(oldTask.Priority)), stringPtr(string(newTask.Priority)))
	}
	if uint64PtrValue(oldTask.AssigneeID) != uint64PtrValue(newTask.AssigneeID) {
		add("assignee_id", formatUint64Ptr(oldTask.AssigneeID), formatUint64Ptr(newTask.AssigneeID))
	}
	if timePtrValue(oldTask.DueAt) != timePtrValue(newTask.DueAt) {
		add("due_at", formatTimePtr(oldTask.DueAt), formatTimePtr(newTask.DueAt))
	}
	if timePtrValue(oldTask.CompletedAt) != timePtrValue(newTask.CompletedAt) {
		add("completed_at", formatTimePtr(oldTask.CompletedAt), formatTimePtr(newTask.CompletedAt))
	}

	return history
}

func stringPtr(value string) *string {
	return &value
}

func uint64PtrValue(value *uint64) string {
	if value == nil {
		return ""
	}

	return strconv.FormatUint(*value, 10)
}

func timePtrValue(value *time.Time) string {
	if value == nil {
		return ""
	}

	return value.UTC().Format(time.RFC3339Nano)
}

func formatUint64Ptr(value *uint64) *string {
	if value == nil {
		return nil
	}

	return stringPtr(strconv.FormatUint(*value, 10))
}

func formatTimePtr(value *time.Time) *string {
	if value == nil {
		return nil
	}

	return stringPtr(value.UTC().Format(time.RFC3339Nano))
}

func (s *TaskService) logInfo(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Info("operation started", append([]any{"op", op}, args...)...)
}

func (s *TaskService) logDebug(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Debug("operation input", append([]any{"op", op}, args...)...)
}
