package models

type TeamStats struct {
	TeamID          uint64 `gorm:"column:team_id"`
	TeamName        string `gorm:"column:team_name"`
	MembersCount    int64  `gorm:"column:members_count"`
	DoneTasksLast7D int64  `gorm:"column:done_tasks_last_7d"`
}

type TeamTopCreator struct {
	TeamID       uint64 `gorm:"column:team_id"`
	TeamName     string `gorm:"column:team_name"`
	UserID       uint64 `gorm:"column:user_id"`
	Username     string `gorm:"column:username"`
	CreatedTasks int64  `gorm:"column:created_tasks"`
	Position     int64  `gorm:"column:position"`
}

type InvalidAssigneeTask struct {
	TaskID     uint64 `gorm:"column:task_id"`
	TeamID     uint64 `gorm:"column:team_id"`
	Title      string `gorm:"column:title"`
	AssigneeID uint64 `gorm:"column:assignee_id"`
}
