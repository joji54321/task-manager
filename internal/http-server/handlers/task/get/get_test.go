package get_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/task/get"
	"taskmanager/internal/http-server/handlers/task/get/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	taskservice "taskmanager/internal/services/task"
	"taskmanager/internal/storage"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	tasks.EXPECT().
		Get(gomock.Any(), taskservice.GetInput{UserID: 1, TaskID: 100}).
		Return(models.Task{
			ID:        100,
			TeamID:    10,
			Title:     "Task",
			Status:    models.TaskStatusTodo,
			Priority:  models.TaskPriorityMedium,
			CreatedBy: 1,
		}, nil)

	rec := testutil.PerformRequest(
		http.MethodGet,
		"/tasks/:id",
		"/tasks/100",
		"",
		get.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusOK)
}

func TestNewNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	tasks.EXPECT().
		Get(gomock.Any(), gomock.Any()).
		Return(models.Task{}, storage.ErrNotFound)

	rec := testutil.PerformRequest(
		http.MethodGet,
		"/tasks/:id",
		"/tasks/100",
		"",
		get.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusNotFound)
}

func TestNewForbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	tasks.EXPECT().
		Get(gomock.Any(), gomock.Any()).
		Return(models.Task{}, taskservice.ErrForbidden)

	rec := testutil.PerformRequest(
		http.MethodGet,
		"/tasks/:id",
		"/tasks/100",
		"",
		get.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusForbidden)
}
