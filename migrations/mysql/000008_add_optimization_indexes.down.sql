ALTER TABLE tasks
    DROP INDEX idx_tasks_team_assignee_id,
    DROP INDEX idx_tasks_team_created_at_created_by,
    DROP INDEX idx_tasks_team_status_completed_at;
