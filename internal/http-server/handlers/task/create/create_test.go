package create_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/task/create"
	"taskmanager/internal/http-server/handlers/task/create/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	taskservice "taskmanager/internal/services/task"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	tasks.EXPECT().
		Create(gomock.Any(), taskservice.CreateInput{
			UserID:      1,
			TeamID:      10,
			Title:       "Task",
			Description: "Description",
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityHigh,
		}).
		Return(models.Task{
			ID:          100,
			TeamID:      10,
			Title:       "Task",
			Description: "Description",
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityHigh,
			CreatedBy:   1,
		}, nil)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/tasks",
		"/tasks",
		`{"team_id":10,"title":"Task","description":"Description","status":"todo","priority":"high"}`,
		create.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusCreated)
}

func TestNewUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/tasks",
		"/tasks",
		`{"team_id":10,"title":"Task"}`,
		create.New(nil, tasks),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusUnauthorized)
}

func TestNewForbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	tasks.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(models.Task{}, taskservice.ErrForbidden)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/tasks",
		"/tasks",
		`{"team_id":10,"title":"Task"}`,
		create.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusForbidden)
}
