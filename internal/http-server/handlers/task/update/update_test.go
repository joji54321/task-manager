package update_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/task/update"
	"taskmanager/internal/http-server/handlers/task/update/mocks"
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
		Update(gomock.Any(), taskservice.UpdateInput{
			UserID:      1,
			TaskID:      100,
			Title:       "Task",
			Description: "Updated",
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityHigh,
		}).
		Return(models.Task{
			ID:          100,
			TeamID:      10,
			Title:       "Task",
			Description: "Updated",
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityHigh,
			CreatedBy:   1,
		}, nil)

	rec := testutil.PerformRequest(
		http.MethodPut,
		"/tasks/:id",
		"/tasks/100",
		`{"title":"Task","description":"Updated","status":"in_progress","priority":"high"}`,
		update.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusOK)
}

func TestNewInvalidRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	rec := testutil.PerformRequest(
		http.MethodPut,
		"/tasks/:id",
		"/tasks/100",
		`{"title":"Task"}`,
		update.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusBadRequest)
}

func TestNewNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	tasks.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		Return(models.Task{}, storage.ErrNotFound)

	rec := testutil.PerformRequest(
		http.MethodPut,
		"/tasks/:id",
		"/tasks/100",
		`{"title":"Task","status":"todo","priority":"medium"}`,
		update.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusNotFound)
}

func TestNewForbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	tasks := mocks.NewMockTask(ctrl)

	tasks.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		Return(models.Task{}, taskservice.ErrForbidden)

	rec := testutil.PerformRequest(
		http.MethodPut,
		"/tasks/:id",
		"/tasks/100",
		`{"title":"Task","status":"todo","priority":"medium"}`,
		update.New(nil, tasks),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusForbidden)
}
