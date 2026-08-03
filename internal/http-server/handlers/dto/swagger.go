package dto

import "time"

type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

type RegisterRequest struct {
	Username string `json:"username" example:"ivan"`
	Email    string `json:"email" example:"ivan@example.com"`
	Password string `json:"password" example:"secret123"`
}

type UserResponse struct {
	ID        uint64    `json:"id" example:"1"`
	Username  string    `json:"username" example:"ivan"`
	Email     string    `json:"email" example:"ivan@example.com"`
	CreatedAt time.Time `json:"created_at" example:"2026-08-03T12:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2026-08-03T12:00:00Z"`
}

type LoginRequest struct {
	Username string `json:"username" example:"ivan"`
	Password string `json:"password" example:"secret123"`
}

type TokenPairResponse struct {
	AccessToken  string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken string `json:"refresh_token" example:"9f6fd8f0-9b4f-4e2f-9d98-91db1d85a0d1"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" example:"9f6fd8f0-9b4f-4e2f-9d98-91db1d85a0d1"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" example:"9f6fd8f0-9b4f-4e2f-9d98-91db1d85a0d1"`
}

type CreateTeamRequest struct {
	Name        string `json:"name" example:"Backend"`
	Description string `json:"description" example:"Backend development team"`
}

type TeamResponse struct {
	ID          uint64    `json:"id" example:"1"`
	Name        string    `json:"name" example:"Backend"`
	Description string    `json:"description" example:"Backend development team"`
	CreatedBy   uint64    `json:"created_by" example:"1"`
	CreatedAt   time.Time `json:"created_at" example:"2026-08-03T12:00:00Z"`
	UpdatedAt   time.Time `json:"updated_at" example:"2026-08-03T12:00:00Z"`
}

type TeamListResponse struct {
	Items []TeamResponse `json:"items"`
}

type InviteTeamMemberRequest struct {
	UserID uint64 `json:"user_id" example:"2"`
	Role   string `json:"role" example:"member" enums:"owner,admin,member"`
}

type TeamMemberResponse struct {
	ID        uint64    `json:"id" example:"1"`
	TeamID    uint64    `json:"team_id" example:"1"`
	UserID    uint64    `json:"user_id" example:"2"`
	InvitedBy uint64    `json:"invited_by" example:"1"`
	Role      string    `json:"role" example:"member" enums:"owner,admin,member"`
	CreatedAt time.Time `json:"created_at" example:"2026-08-03T12:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2026-08-03T12:00:00Z"`
}

type CreateTaskRequest struct {
	TeamID      uint64     `json:"team_id" example:"1"`
	Title       string     `json:"title" example:"Prepare release"`
	Description string     `json:"description" example:"Check migrations and deploy API"`
	Status      string     `json:"status" example:"todo" enums:"todo,in_progress,done,cancelled"`
	Priority    string     `json:"priority" example:"medium" enums:"low,medium,high"`
	AssigneeID  *uint64    `json:"assignee_id" example:"2"`
	DueAt       *time.Time `json:"due_at" example:"2026-08-10T18:00:00Z"`
}

type UpdateTaskRequest struct {
	Title       string     `json:"title" example:"Prepare release"`
	Description string     `json:"description" example:"Check migrations, deploy API and smoke test"`
	Status      string     `json:"status" example:"in_progress" enums:"todo,in_progress,done,cancelled"`
	Priority    string     `json:"priority" example:"high" enums:"low,medium,high"`
	AssigneeID  *uint64    `json:"assignee_id" example:"2"`
	DueAt       *time.Time `json:"due_at" example:"2026-08-10T18:00:00Z"`
}

type TaskResponse struct {
	ID          uint64     `json:"id" example:"1"`
	TeamID      uint64     `json:"team_id" example:"1"`
	Title       string     `json:"title" example:"Prepare release"`
	Description string     `json:"description" example:"Check migrations and deploy API"`
	Status      string     `json:"status" example:"todo" enums:"todo,in_progress,done,cancelled"`
	Priority    string     `json:"priority" example:"medium" enums:"low,medium,high"`
	AssigneeID  *uint64    `json:"assignee_id" example:"2"`
	CreatedBy   uint64     `json:"created_by" example:"1"`
	DueAt       *time.Time `json:"due_at" example:"2026-08-10T18:00:00Z"`
	CompletedAt *time.Time `json:"completed_at" example:"2026-08-10T17:30:00Z"`
	CreatedAt   time.Time  `json:"created_at" example:"2026-08-03T12:00:00Z"`
	UpdatedAt   time.Time  `json:"updated_at" example:"2026-08-03T12:00:00Z"`
}

type TaskListResponse struct {
	Items []TaskResponse `json:"items"`
}

type TaskHistoryResponse struct {
	ID        uint64    `json:"id" example:"1"`
	TaskID    uint64    `json:"task_id" example:"1"`
	UserID    uint64    `json:"user_id" example:"1"`
	Field     string    `json:"field" example:"status"`
	OldValue  *string   `json:"old_value" example:"todo"`
	NewValue  *string   `json:"new_value" example:"in_progress"`
	CreatedAt time.Time `json:"created_at" example:"2026-08-03T12:00:00Z"`
}

type TaskHistoryListResponse struct {
	Items []TaskHistoryResponse `json:"items"`
}

type CreateTaskCommentRequest struct {
	Body string `json:"body" example:"Deployment checklist is ready"`
}

type TaskCommentResponse struct {
	ID        uint64    `json:"id" example:"1"`
	TaskID    uint64    `json:"task_id" example:"1"`
	UserID    uint64    `json:"user_id" example:"1"`
	Body      string    `json:"body" example:"Deployment checklist is ready"`
	CreatedAt time.Time `json:"created_at" example:"2026-08-03T12:00:00Z"`
}

type TaskCommentListResponse struct {
	Items []TaskCommentResponse `json:"items"`
}

type TeamStatsResponse struct {
	TeamID          uint64 `json:"team_id" example:"1"`
	TeamName        string `json:"team_name" example:"Backend"`
	MembersCount    int64  `json:"members_count" example:"5"`
	DoneTasksLast7D int64  `json:"done_tasks_last_7d" example:"12"`
}

type TeamStatsListResponse struct {
	Items []TeamStatsResponse `json:"items"`
}

type TeamTopCreatorResponse struct {
	TeamID       uint64 `json:"team_id" example:"1"`
	TeamName     string `json:"team_name" example:"Backend"`
	UserID       uint64 `json:"user_id" example:"1"`
	Username     string `json:"username" example:"ivan"`
	CreatedTasks int64  `json:"created_tasks" example:"7"`
	Position     int64  `json:"position" example:"1"`
}

type TeamTopCreatorListResponse struct {
	Items []TeamTopCreatorResponse `json:"items"`
}

type InvalidAssigneeTaskResponse struct {
	TaskID     uint64 `json:"task_id" example:"1"`
	TeamID     uint64 `json:"team_id" example:"1"`
	Title      string `json:"title" example:"Prepare release"`
	AssigneeID uint64 `json:"assignee_id" example:"9"`
}

type InvalidAssigneeTaskListResponse struct {
	Items []InvalidAssigneeTaskResponse `json:"items"`
}
