package reportservice_test

import (
	"context"
	"errors"
	"strings"
	"taskmanager/internal/domain/models"
	reportservice "taskmanager/internal/services/report"
	"taskmanager/internal/services/report/mocks"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestGetTeamStatsSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	reports := mocks.NewMockReportRepository(ctrl)
	service := reportservice.New(reports, nil)

	expected := []models.TeamStats{
		{
			TeamID:          1,
			TeamName:        "Backend",
			MembersCount:    3,
			DoneTasksLast7D: 5,
		},
	}

	reports.EXPECT().
		GetTeamStats(gomock.Any()).
		Return(expected, nil)

	actual, err := service.GetTeamStats(context.Background())
	if err != nil {
		t.Fatalf("get team stats: %v", err)
	}
	if len(actual) != 1 {
		t.Fatalf("expected 1 item, got %d", len(actual))
	}
	if actual[0] != expected[0] {
		t.Fatalf("unexpected result: %+v", actual[0])
	}
}

func TestGetTeamStatsRepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	reports := mocks.NewMockReportRepository(ctrl)
	service := reportservice.New(reports, nil)
	expectedErr := errors.New("mysql failed")

	reports.EXPECT().
		GetTeamStats(gomock.Any()).
		Return(nil, expectedErr)

	_, err := service.GetTeamStats(context.Background())
	assertWrappedError(t, err, "get team stats")
}

func TestGetTopTaskCreatorsByTeamSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	reports := mocks.NewMockReportRepository(ctrl)
	service := reportservice.New(reports, nil)

	expected := []models.TeamTopCreator{
		{
			TeamID:       1,
			TeamName:     "Backend",
			UserID:       42,
			Username:     "ivan",
			CreatedTasks: 7,
			Position:     1,
		},
	}

	reports.EXPECT().
		GetTopTaskCreatorsByTeam(gomock.Any()).
		Return(expected, nil)

	actual, err := service.GetTopTaskCreatorsByTeam(context.Background())
	if err != nil {
		t.Fatalf("get top task creators: %v", err)
	}
	if len(actual) != 1 {
		t.Fatalf("expected 1 item, got %d", len(actual))
	}
	if actual[0] != expected[0] {
		t.Fatalf("unexpected result: %+v", actual[0])
	}
}

func TestGetTopTaskCreatorsByTeamRepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	reports := mocks.NewMockReportRepository(ctrl)
	service := reportservice.New(reports, nil)
	expectedErr := errors.New("mysql failed")

	reports.EXPECT().
		GetTopTaskCreatorsByTeam(gomock.Any()).
		Return(nil, expectedErr)

	_, err := service.GetTopTaskCreatorsByTeam(context.Background())
	assertWrappedError(t, err, "get top task creators by team")
}

func TestFindTasksWithInvalidAssigneesSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	reports := mocks.NewMockReportRepository(ctrl)
	service := reportservice.New(reports, nil)

	expected := []models.InvalidAssigneeTask{
		{
			TaskID:     10,
			TeamID:     1,
			Title:      "Task",
			AssigneeID: 99,
		},
	}

	reports.EXPECT().
		FindTasksWithInvalidAssignees(gomock.Any()).
		Return(expected, nil)

	actual, err := service.FindTasksWithInvalidAssignees(context.Background())
	if err != nil {
		t.Fatalf("find invalid assignees: %v", err)
	}
	if len(actual) != 1 {
		t.Fatalf("expected 1 item, got %d", len(actual))
	}
	if actual[0] != expected[0] {
		t.Fatalf("unexpected result: %+v", actual[0])
	}
}

func TestFindTasksWithInvalidAssigneesRepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	reports := mocks.NewMockReportRepository(ctrl)
	service := reportservice.New(reports, nil)
	expectedErr := errors.New("mysql failed")

	reports.EXPECT().
		FindTasksWithInvalidAssignees(gomock.Any()).
		Return(nil, expectedErr)

	_, err := service.FindTasksWithInvalidAssignees(context.Background())
	assertWrappedError(t, err, "find tasks with invalid assignees")
}

func assertWrappedError(t *testing.T, err error, message string) {
	t.Helper()

	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), message) {
		t.Fatalf("expected error to contain %q, got %v", message, err)
	}
}
