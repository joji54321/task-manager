package taskservice_test

import (
	"context"
	"errors"
	"testing"

	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	taskservice "taskmanager/internal/services/task"
	"taskmanager/internal/services/task/mocks"
	"taskmanager/internal/storage"

	"go.uber.org/mock/gomock"
)

func TestCreateSuccess(t *testing.T) {
	fx := newFixture(t)

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)
	fx.tx.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(runTx)
	fx.tasks.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, task models.Task) (models.Task, error) {
			if task.Title != "Task" {
				t.Fatalf("expected trimmed title %q, got %q", "Task", task.Title)
			}
			if task.Description != "Description" {
				t.Fatalf("expected trimmed description %q, got %q", "Description", task.Description)
			}
			if task.Status != models.TaskStatusTodo {
				t.Fatalf("expected default status %q, got %q", models.TaskStatusTodo, task.Status)
			}
			if task.Priority != models.TaskPriorityMedium {
				t.Fatalf("expected default priority %q, got %q", models.TaskPriorityMedium, task.Priority)
			}
			task.ID = 100
			return task, nil
		})
	fx.history.EXPECT().
		CreateHistory(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, history models.TaskHistory) (models.TaskHistory, error) {
			if history.TaskID != 100 {
				t.Fatalf("expected history task id 100, got %d", history.TaskID)
			}
			if history.FieldName != "created" {
				t.Fatalf("expected created history, got %q", history.FieldName)
			}
			return history, nil
		})
	fx.cache.EXPECT().
		InvalidateTeamTasks(gomock.Any(), uint64(10)).
		Return(nil)

	task, err := fx.service.Create(context.Background(), taskservice.CreateInput{
		UserID:      1,
		TeamID:      10,
		Title:       " Task ",
		Description: " Description ",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if task.ID != 100 {
		t.Fatalf("expected task id 100, got %d", task.ID)
	}
}

func TestCreateForbiddenWhenUserNotMember(t *testing.T) {
	fx := newFixture(t)

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(models.TeamMember{}, storage.ErrNotFound)

	_, err := fx.service.Create(context.Background(), taskservice.CreateInput{
		UserID: 1,
		TeamID: 10,
		Title:  "Task",
	})
	if !errors.Is(err, taskservice.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestGetSuccess(t *testing.T) {
	fx := newFixture(t)

	fx.tasks.EXPECT().
		GetByID(gomock.Any(), uint64(100)).
		Return(task(100, 10, 2), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)

	actual, err := fx.service.Get(context.Background(), taskservice.GetInput{
		UserID: 1,
		TaskID: 100,
	})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if actual.ID != 100 {
		t.Fatalf("expected task id 100, got %d", actual.ID)
	}
}

func TestGetForbiddenWhenUserNotMember(t *testing.T) {
	fx := newFixture(t)

	fx.tasks.EXPECT().
		GetByID(gomock.Any(), uint64(100)).
		Return(task(100, 10, 2), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(models.TeamMember{}, storage.ErrNotFound)

	_, err := fx.service.Get(context.Background(), taskservice.GetInput{
		UserID: 1,
		TaskID: 100,
	})
	if !errors.Is(err, taskservice.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestListReturnsCacheHit(t *testing.T) {
	fx := newFixture(t)
	expected := []models.Task{task(100, 10, 1)}

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)
	fx.cache.EXPECT().
		GetTeamTasks(gomock.Any(), uint64(10), nil, nil, repository.Pagination{}).
		Return(expected, true, nil)

	actual, err := fx.service.List(context.Background(), taskservice.ListInput{
		UserID: 1,
		TeamID: 10,
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(actual) != 1 || actual[0].ID != expected[0].ID {
		t.Fatalf("unexpected result: %+v", actual)
	}
}

func TestListCacheMissSetsCache(t *testing.T) {
	fx := newFixture(t)
	expected := []models.Task{task(100, 10, 1)}

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)
	fx.cache.EXPECT().
		GetTeamTasks(gomock.Any(), uint64(10), nil, nil, repository.Pagination{}).
		Return(nil, false, nil)
	fx.tasks.EXPECT().
		List(gomock.Any(), uint64(10), nil, nil, repository.Pagination{}).
		Return(expected, nil)
	fx.cache.EXPECT().
		SetTeamTasks(gomock.Any(), uint64(10), nil, nil, repository.Pagination{}, expected).
		Return(nil)

	actual, err := fx.service.List(context.Background(), taskservice.ListInput{
		UserID: 1,
		TeamID: 10,
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(actual) != 1 {
		t.Fatalf("expected 1 task, got %d", len(actual))
	}
}

func TestUpdateSuccessCreatesHistoryAndInvalidatesCache(t *testing.T) {
	fx := newFixture(t)

	fx.tasks.EXPECT().
		GetByID(gomock.Any(), uint64(100)).
		Return(task(100, 10, 1), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleOwner), nil)
	fx.tx.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(runTx)
	fx.tasks.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, task models.Task) (models.Task, error) {
			return task, nil
		})
	fx.history.EXPECT().
		CreateHistory(gomock.Any(), gomock.Any()).
		Return(models.TaskHistory{}, nil).
		Times(3)
	fx.cache.EXPECT().
		InvalidateTeamTasks(gomock.Any(), uint64(10)).
		Return(nil)

	actual, err := fx.service.Update(context.Background(), taskservice.UpdateInput{
		UserID:      1,
		TaskID:      100,
		Title:       "Updated",
		Description: "Description",
		Status:      models.TaskStatusInProgress,
		Priority:    models.TaskPriorityHigh,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if actual.Title != "Updated" {
		t.Fatalf("expected updated title, got %q", actual.Title)
	}
}

func TestUpdateForbiddenWhenMemberCannotUpdate(t *testing.T) {
	fx := newFixture(t)

	fx.tasks.EXPECT().
		GetByID(gomock.Any(), uint64(100)).
		Return(task(100, 10, 2), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)

	_, err := fx.service.Update(context.Background(), taskservice.UpdateInput{
		UserID:   1,
		TaskID:   100,
		Title:    "Updated",
		Status:   models.TaskStatusTodo,
		Priority: models.TaskPriorityMedium,
	})
	if !errors.Is(err, taskservice.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestListHistorySuccess(t *testing.T) {
	fx := newFixture(t)
	expected := []models.TaskHistory{{ID: 1, TaskID: 100, ChangedBy: 1, FieldName: "status"}}

	fx.tasks.EXPECT().
		GetByID(gomock.Any(), uint64(100)).
		Return(task(100, 10, 1), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)
	fx.history.EXPECT().
		ListHistory(gomock.Any(), uint64(100), repository.Pagination{}).
		Return(expected, nil)

	actual, err := fx.service.ListHistory(context.Background(), taskservice.ListHistoryInput{
		UserID: 1,
		TaskID: 100,
	})
	if err != nil {
		t.Fatalf("list history: %v", err)
	}
	if len(actual) != 1 || actual[0].ID != expected[0].ID {
		t.Fatalf("unexpected result: %+v", actual)
	}
}

func TestAddCommentSuccess(t *testing.T) {
	fx := newFixture(t)

	fx.tasks.EXPECT().
		GetByID(gomock.Any(), uint64(100)).
		Return(task(100, 10, 1), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)
	fx.comments.EXPECT().
		CreateComment(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, comment models.TaskComment) (models.TaskComment, error) {
			if comment.Body != "comment" {
				t.Fatalf("expected trimmed comment body %q, got %q", "comment", comment.Body)
			}
			comment.ID = 1
			return comment, nil
		})

	comment, err := fx.service.AddComment(context.Background(), taskservice.AddCommentInput{
		UserID: 1,
		TaskID: 100,
		Body:   " comment ",
	})
	if err != nil {
		t.Fatalf("add comment: %v", err)
	}
	if comment.ID != 1 {
		t.Fatalf("expected comment id 1, got %d", comment.ID)
	}
}

func TestListCommentsSuccess(t *testing.T) {
	fx := newFixture(t)
	expected := []models.TaskComment{{ID: 1, TaskID: 100, UserID: 1, Body: "comment"}}

	fx.tasks.EXPECT().
		GetByID(gomock.Any(), uint64(100)).
		Return(task(100, 10, 1), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)
	fx.comments.EXPECT().
		ListComments(gomock.Any(), uint64(100), repository.Pagination{}).
		Return(expected, nil)

	actual, err := fx.service.ListComments(context.Background(), taskservice.ListCommentsInput{
		UserID: 1,
		TaskID: 100,
	})
	if err != nil {
		t.Fatalf("list comments: %v", err)
	}
	if len(actual) != 1 || actual[0].ID != expected[0].ID {
		t.Fatalf("unexpected result: %+v", actual)
	}
}

type fixture struct {
	tasks    *mocks.MockTaskRepository
	history  *mocks.MockTaskHistoryRepository
	comments *mocks.MockTaskCommentRepository
	members  *mocks.MockTeamMemberRepository
	cache    *mocks.MockTaskCache
	tx       *mocks.MockTransactionManager
	service  *taskservice.TaskService
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTaskRepository(ctrl)
	history := mocks.NewMockTaskHistoryRepository(ctrl)
	comments := mocks.NewMockTaskCommentRepository(ctrl)
	members := mocks.NewMockTeamMemberRepository(ctrl)
	cache := mocks.NewMockTaskCache(ctrl)
	tx := mocks.NewMockTransactionManager(ctrl)

	return fixture{
		tasks:    tasks,
		history:  history,
		comments: comments,
		members:  members,
		cache:    cache,
		tx:       tx,
		service:  taskservice.New(tasks, history, comments, members, cache, tx, nil),
	}
}

func runTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func task(id uint64, teamID uint64, createdBy uint64) models.Task {
	return models.Task{
		ID:          id,
		TeamID:      teamID,
		Title:       "Task",
		Description: "Description",
		Status:      models.TaskStatusTodo,
		Priority:    models.TaskPriorityMedium,
		CreatedBy:   createdBy,
	}
}

func member(teamID uint64, userID uint64, role models.TeamRole) models.TeamMember {
	return models.TeamMember{
		TeamID: teamID,
		UserID: userID,
		Role:   role,
	}
}
