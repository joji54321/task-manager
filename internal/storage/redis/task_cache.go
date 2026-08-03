package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type TaskCache struct {
	client    *goredis.Client
	keyPrefix string
	ttl       time.Duration
}

func NewTaskCache(
	client *goredis.Client,
	keyPrefix string,
	ttl time.Duration,
) *TaskCache {
	return &TaskCache{
		client:    client,
		keyPrefix: strings.TrimRight(keyPrefix, ":"),
		ttl:       ttl,
	}
}

var _ repository.TaskCache = (*TaskCache)(nil)

func (c *TaskCache) GetTeamTasks(
	ctx context.Context,
	teamID uint64,
	status *models.TaskStatus,
	assigneeID *uint64,
	pagination repository.Pagination,
) ([]models.Task, bool, error) {
	var tasks []models.Task

	data, err := c.client.Get(ctx, c.teamTasksKey(teamID, status, assigneeID, pagination)).Bytes()
	if err == goredis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get team tasks cache: %w", err)
	}

	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, false, fmt.Errorf("decode team tasks cache: %w", err)
	}

	return tasks, true, nil
}

func (c *TaskCache) SetTeamTasks(
	ctx context.Context,
	teamID uint64,
	status *models.TaskStatus,
	assigneeID *uint64,
	pagination repository.Pagination,
	tasks []models.Task,
) error {
	key := c.teamTasksKey(teamID, status, assigneeID, pagination)
	indexKey := c.teamTasksIndexKey(teamID)

	data, err := json.Marshal(tasks)
	if err != nil {
		return fmt.Errorf("encode team tasks cache: %w", err)
	}

	pipe := c.client.TxPipeline()
	pipe.Set(ctx, key, data, c.ttl)
	pipe.SAdd(ctx, indexKey, key)
	pipe.Expire(ctx, indexKey, c.ttl)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("set team tasks cache: %w", err)
	}

	return nil
}

func (c *TaskCache) InvalidateTeamTasks(
	ctx context.Context,
	teamID uint64,
) error {
	indexKey := c.teamTasksIndexKey(teamID)

	keys, err := c.client.SMembers(ctx, indexKey).Result()
	if err != nil {
		return fmt.Errorf("get team tasks cache index: %w", err)
	}

	if len(keys) == 0 {
		if err := c.client.Del(ctx, indexKey).Err(); err != nil {
			return fmt.Errorf("delete team tasks cache index: %w", err)
		}

		return nil
	}

	keys = append(keys, indexKey)
	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("delete team tasks cache: %w", err)
	}

	return nil
}

func (c *TaskCache) teamTasksIndexKey(teamID uint64) string {
	return fmt.Sprintf("%s:team:%d:tasks:index", c.keyPrefix, teamID)
}

func (c *TaskCache) teamTasksKey(
	teamID uint64,
	status *models.TaskStatus,
	assigneeID *uint64,
	pagination repository.Pagination,
) string {
	filter := struct {
		Status     string `json:"status,omitempty"`
		AssigneeID string `json:"assignee_id,omitempty"`
		Limit      int    `json:"limit"`
		Offset     int    `json:"offset"`
	}{
		Limit:  pagination.Normalize().Limit,
		Offset: pagination.Normalize().Offset,
	}

	if status != nil {
		filter.Status = string(*status)
	}
	if assigneeID != nil {
		filter.AssigneeID = strconv.FormatUint(*assigneeID, 10)
	}

	data, _ := json.Marshal(filter)
	sum := sha256.Sum256(data)

	return fmt.Sprintf(
		"%s:team:%d:tasks:list:%s",
		c.keyPrefix,
		teamID,
		hex.EncodeToString(sum[:]),
	)
}
