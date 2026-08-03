package report

import "taskmanager/internal/domain/models"

type TeamStatsResponse struct {
	TeamID          uint64 `json:"team_id"`
	TeamName        string `json:"team_name"`
	MembersCount    int64  `json:"members_count"`
	DoneTasksLast7D int64  `json:"done_tasks_last_7d"`
}

type TeamTopCreatorResponse struct {
	TeamID       uint64 `json:"team_id"`
	TeamName     string `json:"team_name"`
	UserID       uint64 `json:"user_id"`
	Username     string `json:"username"`
	CreatedTasks int64  `json:"created_tasks"`
	Position     int64  `json:"position"`
}

type InvalidAssigneeTaskResponse struct {
	TaskID     uint64 `json:"task_id"`
	TeamID     uint64 `json:"team_id"`
	Title      string `json:"title"`
	AssigneeID uint64 `json:"assignee_id"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func TeamStatsToResponse(stats models.TeamStats) TeamStatsResponse {
	return TeamStatsResponse{
		TeamID:          stats.TeamID,
		TeamName:        stats.TeamName,
		MembersCount:    stats.MembersCount,
		DoneTasksLast7D: stats.DoneTasksLast7D,
	}
}

func TeamTopCreatorToResponse(creator models.TeamTopCreator) TeamTopCreatorResponse {
	return TeamTopCreatorResponse{
		TeamID:       creator.TeamID,
		TeamName:     creator.TeamName,
		UserID:       creator.UserID,
		Username:     creator.Username,
		CreatedTasks: creator.CreatedTasks,
		Position:     creator.Position,
	}
}

func InvalidAssigneeTaskToResponse(task models.InvalidAssigneeTask) InvalidAssigneeTaskResponse {
	return InvalidAssigneeTaskResponse{
		TaskID:     task.TaskID,
		TeamID:     task.TeamID,
		Title:      task.Title,
		AssigneeID: task.AssigneeID,
	}
}
