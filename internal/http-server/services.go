package httpserver

import (
	"context"
	"taskmanager/internal/domain/models"
	authservice "taskmanager/internal/services/auth"
	reportservice "taskmanager/internal/services/report"
	taskservice "taskmanager/internal/services/task"
	teamservice "taskmanager/internal/services/team"
)

type Services struct {
	Auth   Auth
	Team   Team
	Task   Task
	Report Report
}

type Auth interface {
	Register(ctx context.Context, in authservice.RegisterInput) (models.User, error)
	Login(ctx context.Context, in authservice.LoginInput) (models.TokenPair, error)
	Refresh(ctx context.Context, in authservice.RefreshInput) (models.TokenPair, error)
	Logout(ctx context.Context, in authservice.LogoutInput) error
}

type Team interface {
	Create(ctx context.Context, in teamservice.CreateInput) (models.Team, error)
	Get(ctx context.Context, in teamservice.GetInput) (models.Team, error)
	ListByUserID(ctx context.Context, in teamservice.ListByUserIDInput) ([]models.Team, error)
	Invite(ctx context.Context, in teamservice.InviteInput) (models.TeamMember, error)
}

type Task interface {
	Create(ctx context.Context, in taskservice.CreateInput) (models.Task, error)
	Get(ctx context.Context, in taskservice.GetInput) (models.Task, error)
	List(ctx context.Context, in taskservice.ListInput) ([]models.Task, error)
	Update(ctx context.Context, in taskservice.UpdateInput) (models.Task, error)
	ListHistory(ctx context.Context, in taskservice.ListHistoryInput) ([]models.TaskHistory, error)
	AddComment(ctx context.Context, in taskservice.AddCommentInput) (models.TaskComment, error)
	ListComments(ctx context.Context, in taskservice.ListCommentsInput) ([]models.TaskComment, error)
}

type Report interface {
	GetTeamStats(ctx context.Context) ([]models.TeamStats, error)
	GetTopTaskCreatorsByTeam(ctx context.Context) ([]models.TeamTopCreator, error)
	FindTasksWithInvalidAssignees(ctx context.Context) ([]models.InvalidAssigneeTask, error)
}

var _ Auth = (*authservice.AuthService)(nil)
var _ Team = (*teamservice.TeamService)(nil)
var _ Task = (*taskservice.TaskService)(nil)
var _ Report = (*reportservice.ReportService)(nil)
