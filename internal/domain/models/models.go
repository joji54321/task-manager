package models

import "errors"

var (
	ErrInvalidUserID       = errors.New("invalid user id")
	ErrInvalidTeamID       = errors.New("invalid team id")
	ErrInvalidTeamName     = errors.New("invalid team name")
	ErrInvalidTeamRole     = errors.New("invalid team role")
	ErrInvalidTaskID       = errors.New("invalid task id")
	ErrInvalidTaskTitle    = errors.New("invalid task title")
	ErrInvalidTaskStatus   = errors.New("invalid task status")
	ErrInvalidTaskPriority = errors.New("invalid task priority")
	ErrInvalidCommentBody  = errors.New("invalid comment body")
	ErrInvalidUsername     = errors.New("invalid username")
	ErrInvalidEmail        = errors.New("invalid email")
	ErrInvalidPasswordHash = errors.New("invalid password hash")
	ErrInvalidHistoryField = errors.New("invalid history field")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
)
