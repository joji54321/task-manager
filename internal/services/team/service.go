package teamservice

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/logger"
	"taskmanager/internal/repository"
	"taskmanager/internal/storage"
)

var (
	ErrForbidden     = errors.New("forbidden")
	ErrAlreadyMember = errors.New("user is already a team member")
)

type TeamService struct {
	teams    repository.TeamRepository
	members  repository.TeamMemberRepository
	users    repository.UserRepository
	tx       repository.TransactionManager
	notifier InviteNotifier
	log      logger.Logger
}

type InviteNotifier interface {
	SendTeamInvite(ctx context.Context, email string, teamName string) error
}

func New(
	teams repository.TeamRepository,
	members repository.TeamMemberRepository,
	users repository.UserRepository,
	tx repository.TransactionManager,
	notifier InviteNotifier,
	log logger.Logger,
) *TeamService {
	return &TeamService{
		teams:    teams,
		members:  members,
		users:    users,
		tx:       tx,
		notifier: notifier,
		log:      log,
	}
}

func (s *TeamService) Create(
	ctx context.Context,
	in CreateInput,
) (models.Team, error) {
	op := "teamservice.Create"
	s.logDebug(op, "user_id", in.UserID, "name", in.Name)

	if _, err := s.users.GetByID(ctx, in.UserID); err != nil {
		return models.Team{}, fmt.Errorf("get team creator: %w", err)
	}

	team := models.Team{
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		CreatedBy:   in.UserID,
	}

	if err := team.Validate(); err != nil {
		return models.Team{}, err
	}

	var created models.Team
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.teams.Create(txCtx, team)
		if err != nil {
			return fmt.Errorf("create team: %w", err)
		}

		owner := models.TeamMember{
			TeamID: created.ID,
			UserID: in.UserID,
			Role:   models.RoleOwner,
		}

		if err := owner.Validate(); err != nil {
			return err
		}

		if _, err := s.members.AddMember(txCtx, owner); err != nil {
			return fmt.Errorf("add team owner: %w", err)
		}

		return nil
	})
	if err != nil {
		return models.Team{}, err
	}

	return created, nil
}

func (s *TeamService) Get(
	ctx context.Context,
	in GetInput,
) (models.Team, error) {
	op := "teamservice.Get"
	s.logDebug(op, "user_id", in.UserID, "team_id", in.TeamID)

	if _, err := s.requireMember(ctx, in.TeamID, in.UserID); err != nil {
		return models.Team{}, err
	}

	team, err := s.teams.GetByID(ctx, in.TeamID)
	if err != nil {
		return models.Team{}, fmt.Errorf("get team: %w", err)
	}

	return team, nil
}

func (s *TeamService) ListByUserID(
	ctx context.Context,
	in ListByUserIDInput,
) ([]models.Team, error) {
	op := "teamservice.ListByUserID"
	s.logDebug(op, "user_id", in.UserID, "limit", in.Pagination.Limit, "offset", in.Pagination.Offset)

	if _, err := s.users.GetByID(ctx, in.UserID); err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	teams, err := s.teams.ListByUserID(ctx, in.UserID, in.Pagination)
	if err != nil {
		return nil, fmt.Errorf("list user teams: %w", err)
	}

	return teams, nil
}

func (s *TeamService) Invite(
	ctx context.Context,
	in InviteInput,
) (models.TeamMember, error) {
	op := "teamservice.Invite"
	s.logDebug(op, "actor_id", in.ActorID, "team_id", in.TeamID, "user_id", in.UserID, "role", in.Role)

	role := in.Role
	if role == "" {
		role = models.RoleMember
	}
	if role == models.RoleOwner {
		return models.TeamMember{}, models.ErrInvalidTeamRole
	}

	actor, err := s.requireMember(ctx, in.TeamID, in.ActorID)
	if err != nil {
		return models.TeamMember{}, err
	}
	if !canInvite(actor.Role) {
		return models.TeamMember{}, ErrForbidden
	}

	invitedUser, err := s.users.GetByID(ctx, in.UserID)
	if err != nil {
		return models.TeamMember{}, fmt.Errorf("get invited user: %w", err)
	}

	team, err := s.teams.GetByID(ctx, in.TeamID)
	if err != nil {
		return models.TeamMember{}, fmt.Errorf("get team: %w", err)
	}

	if _, err := s.members.GetMember(ctx, in.TeamID, in.UserID); err == nil {
		return models.TeamMember{}, ErrAlreadyMember
	} else if !errors.Is(err, storage.ErrNotFound) {
		return models.TeamMember{}, fmt.Errorf("get invited member: %w", err)
	}

	member := models.TeamMember{
		TeamID:    in.TeamID,
		UserID:    in.UserID,
		Role:      role,
		InvitedBy: &in.ActorID,
	}

	if err := member.Validate(); err != nil {
		return models.TeamMember{}, err
	}

	created, err := s.members.AddMember(ctx, member)
	if err != nil {
		return models.TeamMember{}, fmt.Errorf("add team member: %w", err)
	}

	s.sendInviteNotification(ctx, invitedUser.Email, team.Name)

	return created, nil
}

func (s *TeamService) ListMembers(
	ctx context.Context,
	in ListMembersInput,
) ([]models.TeamMember, error) {
	op := "teamservice.ListMembers"
	s.logDebug(op, "user_id", in.UserID, "team_id", in.TeamID, "limit", in.Pagination.Limit, "offset", in.Pagination.Offset)

	if _, err := s.requireMember(ctx, in.TeamID, in.UserID); err != nil {
		return nil, err
	}

	members, err := s.members.ListMembers(ctx, in.TeamID, in.Pagination)
	if err != nil {
		return nil, fmt.Errorf("list team members: %w", err)
	}

	return members, nil
}

func (s *TeamService) requireMember(
	ctx context.Context,
	teamID uint64,
	userID uint64,
) (models.TeamMember, error) {
	op := "teamservice.requireMember"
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

func (s *TeamService) sendInviteNotification(
	ctx context.Context,
	email string,
	teamName string,
) {
	const op = "teamservice.sendInviteNotification"

	if s.notifier == nil {
		return
	}

	if err := s.notifier.SendTeamInvite(ctx, email, teamName); err != nil && s.log != nil {
		s.log.Warn("send invite notification failed", "op", op, "email", email, "team_name", teamName, "error", err.Error())
	}
}

func canInvite(role models.TeamRole) bool {
	return role == models.RoleOwner || role == models.RoleAdmin
}

func (s *TeamService) logInfo(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Info("operation started", append([]any{"op", op}, args...)...)
}

func (s *TeamService) logDebug(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Debug("operation input", append([]any{"op", op}, args...)...)
}
