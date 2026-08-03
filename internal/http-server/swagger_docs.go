package httpserver

import "taskmanager/internal/http-server/handlers/dto"

var _ = dto.ErrorResponse{}

// swaggerAuthRegister documents user registration.
//
//	@Summary		Register user
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.RegisterRequest	true	"register payload"
//	@Success		201		{object}	dto.UserResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		409		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/register [post]
func swaggerAuthRegister() {}

// swaggerAuthLogin documents user login.
//
//	@Summary		Login user
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.LoginRequest	true	"login payload"
//	@Success		200		{object}	dto.TokenPairResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/login [post]
func swaggerAuthLogin() {}

// swaggerAuthRefresh documents token refresh.
//
//	@Summary		Refresh token pair
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.RefreshRequest	true	"refresh payload"
//	@Success		200		{object}	dto.TokenPairResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/refresh [post]
func swaggerAuthRefresh() {}

// swaggerAuthLogout documents logout.
//
//	@Summary		Logout user
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.LogoutRequest	true	"logout payload"
//	@Success		204
//	@Failure		400	{object}	dto.ErrorResponse
//	@Failure		500	{object}	dto.ErrorResponse
//	@Router			/logout [post]
func swaggerAuthLogout() {}

// swaggerHealth documents health check.
//
//	@Summary		Health check
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	dto.HealthResponse
//	@Router			/health [get]
func swaggerHealth() {}

// swaggerMetrics documents Prometheus metrics.
//
//	@Summary		Prometheus metrics
//	@Tags			system
//	@Produce		plain
//	@Success		200	{string}	string
//	@Router			/metrics [get]
func swaggerMetrics() {}

// swaggerTeamCreate documents team creation.
//
//	@Summary		Create team
//	@Tags			teams
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.CreateTeamRequest	true	"team payload"
//	@Success		201		{object}	dto.TeamResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/teams [post]
func swaggerTeamCreate() {}

// swaggerTeamList documents team list.
//
//	@Summary		List user teams
//	@Tags			teams
//	@Security		BearerAuth
//	@Produce		json
//	@Param			limit	query		int	false	"limit"
//	@Param			offset	query		int	false	"offset"
//	@Success		200		{object}	dto.TeamListResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/teams [get]
func swaggerTeamList() {}

// swaggerTeamGet documents team get.
//
//	@Summary		Get team
//	@Tags			teams
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path		int	true	"team id"
//	@Success		200	{object}	dto.TeamResponse
//	@Failure		400	{object}	dto.ErrorResponse
//	@Failure		401	{object}	dto.ErrorResponse
//	@Failure		403	{object}	dto.ErrorResponse
//	@Failure		404	{object}	dto.ErrorResponse
//	@Failure		500	{object}	dto.ErrorResponse
//	@Router			/teams/{id} [get]
func swaggerTeamGet() {}

// swaggerTeamInvite documents team invitation.
//
//	@Summary		Invite user to team
//	@Tags			teams
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int		true	"team id"
//	@Param			request	body		dto.InviteTeamMemberRequest	true	"invite payload"
//	@Success		201		{object}	dto.TeamMemberResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		409		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/teams/{id}/invite [post]
func swaggerTeamInvite() {}

// swaggerTaskCreate documents task creation.
//
//	@Summary		Create task
//	@Tags			tasks
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.CreateTaskRequest	true	"task payload"
//	@Success		201		{object}	dto.TaskResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/tasks [post]
func swaggerTaskCreate() {}

// swaggerTaskList documents task list.
//
//	@Summary		List tasks
//	@Tags			tasks
//	@Security		BearerAuth
//	@Produce		json
//	@Param			team_id		query		int		true	"team id"
//	@Param			status		query		string	false	"todo, in_progress, done, cancelled"
//	@Param			assignee_id	query		int		false	"assignee id"
//	@Param			limit		query		int		false	"limit"
//	@Param			offset		query		int		false	"offset"
//	@Success		200			{object}	dto.TaskListResponse
//	@Failure		400			{object}	dto.ErrorResponse
//	@Failure		401			{object}	dto.ErrorResponse
//	@Failure		403			{object}	dto.ErrorResponse
//	@Failure		500			{object}	dto.ErrorResponse
//	@Router			/tasks [get]
func swaggerTaskList() {}

// swaggerTaskGet documents task get.
//
//	@Summary		Get task
//	@Tags			tasks
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path		int	true	"task id"
//	@Success		200	{object}	dto.TaskResponse
//	@Failure		400	{object}	dto.ErrorResponse
//	@Failure		401	{object}	dto.ErrorResponse
//	@Failure		403	{object}	dto.ErrorResponse
//	@Failure		404	{object}	dto.ErrorResponse
//	@Failure		500	{object}	dto.ErrorResponse
//	@Router			/tasks/{id} [get]
func swaggerTaskGet() {}

// swaggerTaskUpdate documents task update.
//
//	@Summary		Update task
//	@Tags			tasks
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int		true	"task id"
//	@Param			request	body		dto.UpdateTaskRequest	true	"task payload"
//	@Success		200		{object}	dto.TaskResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/tasks/{id} [put]
func swaggerTaskUpdate() {}

// swaggerTaskHistory documents task history.
//
//	@Summary		List task history
//	@Tags			tasks
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id		path		int	true	"task id"
//	@Param			limit	query		int	false	"limit"
//	@Param			offset	query		int	false	"offset"
//	@Success		200		{object}	dto.TaskHistoryListResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/tasks/{id}/history [get]
func swaggerTaskHistory() {}

// swaggerTaskCommentCreate documents task comment creation.
//
//	@Summary		Add task comment
//	@Tags			tasks
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int		true	"task id"
//	@Param			request	body		dto.CreateTaskCommentRequest	true	"comment payload"
//	@Success		201		{object}	dto.TaskCommentResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/tasks/{id}/comments [post]
func swaggerTaskCommentCreate() {}

// swaggerTaskCommentList documents task comments.
//
//	@Summary		List task comments
//	@Tags			tasks
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id		path		int	true	"task id"
//	@Param			limit	query		int	false	"limit"
//	@Param			offset	query		int	false	"offset"
//	@Success		200		{object}	dto.TaskCommentListResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{object}	dto.ErrorResponse
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/tasks/{id}/comments [get]
func swaggerTaskCommentList() {}

// swaggerReportTeamStats documents team stats report.
//
//	@Summary		Get team stats report
//	@Tags			reports
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	dto.TeamStatsListResponse
//	@Failure		401	{object}	dto.ErrorResponse
//	@Failure		500	{object}	dto.ErrorResponse
//	@Router			/reports/team-stats [get]
func swaggerReportTeamStats() {}

// swaggerReportTopCreators documents top task creators report.
//
//	@Summary		Get top task creators by team report
//	@Tags			reports
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	dto.TeamTopCreatorListResponse
//	@Failure		401	{object}	dto.ErrorResponse
//	@Failure		500	{object}	dto.ErrorResponse
//	@Router			/reports/top-task-creators [get]
func swaggerReportTopCreators() {}

// swaggerReportInvalidAssignees documents invalid assignees report.
//
//	@Summary		Find tasks with invalid assignees
//	@Tags			reports
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	dto.InvalidAssigneeTaskListResponse
//	@Failure		401	{object}	dto.ErrorResponse
//	@Failure		500	{object}	dto.ErrorResponse
//	@Router			/reports/invalid-assignees [get]
func swaggerReportInvalidAssignees() {}
