ALTER TABLE tasks
    ADD INDEX idx_tasks_team_status_completed_at (team_id, status, completed_at),
    ADD INDEX idx_tasks_team_created_at_created_by (team_id, created_at, created_by),
    ADD INDEX idx_tasks_team_assignee_id (team_id, assignee_id, id);
