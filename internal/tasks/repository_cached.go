package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/metrics"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type cachedTaskRepository struct {
	dbRepo TaskRepository
	rdb    *redis.Client
	ttl    time.Duration
}

func NewCachedRepository(dbRepo TaskRepository, rdb *redis.Client, ttl time.Duration) *cachedTaskRepository {
	return &cachedTaskRepository{
		dbRepo: dbRepo,
		rdb:    rdb,
		ttl:    ttl,
	}
}

func taskCacheKey(id int64) string {
	return "task:id:" + strconv.FormatInt(id, 10)
}

// tasks:list:user:<userID>:v:<version_number>:status:<status>:limit:<limit>:offset:<offset>
func taskListCacheKey(userID uuid.UUID, version int, filter TaskFilter, page Page) string {
	var status string
	if filter.Status != nil {
		status = filter.Status.String()
	} else {
		status = "any"
	}
	key := "tasks:list:user:" + userID.String() +
		":v:" + strconv.Itoa(version) +
		":status:" + status +
		":limit:" + strconv.Itoa(page.Limit) +
		":offset:" + strconv.Itoa(page.Offset)
	return key

}

// tasks:version:user:<userID>
func userVersionCacheKey(userID uuid.UUID) string {
	return "tasks:version:user:" + userID.String()
}

type cachedList struct {
	Items  []Task `json:"items"`
	Total  int    `json:"total"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

func (r *cachedTaskRepository) GetByID(ctx context.Context, id int64) (Task, error) {
	var task Task
	bytes, err := r.rdb.Get(ctx, taskCacheKey(id)).Bytes()

	if err == nil {
		err = json.Unmarshal(bytes, &task)
		if err == nil {
			metrics.CacheHit("task")
			return task, nil
		}
		logger.Warn(ctx, "failed to unmarshal task from cache", "task_id", id, "error", err)
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		return Task{}, err
	}
	if err != nil && errors.Is(err, redis.Nil) {
		metrics.CacheMiss("task")
		logger.Debug(ctx, "cache miss for task", "task_id", id)
	}

	task, err = r.dbRepo.GetByID(ctx, id)
	if err != nil {
		return Task{}, err
	}

	bytes, err = json.Marshal(task)
	status := r.rdb.Set(ctx, taskCacheKey(id), bytes, r.ttl)
	if status.Err() != nil {
		logger.Warn(ctx, "failed to set task in cache", "task_id", id, "error", status.Err())
	}

	return task, nil
}

func (r *cachedTaskRepository) List(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error) {
	versionStr, err := r.rdb.Get(ctx, userVersionCacheKey(f.UserID)).Result()
	version := 0
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			return nil, 0, err
		}
	} else {
		version, err = strconv.Atoi(versionStr)
		if err != nil {
			logger.Warn(ctx, "invalid version in cache, resetting", "user_id", f.UserID, "version_str", versionStr)
		}
	}

	cacheKey := taskListCacheKey(f.UserID, version, f, p)

	var cached cachedList

	bytes, err := r.rdb.Get(ctx, cacheKey).Bytes()
	if err == nil {
		err = json.Unmarshal(bytes, &cached)
		if err == nil {
			metrics.CacheHit("list")
			return cached.Items, cached.Total, nil
		}
		logger.Warn(ctx, "failed to unmarshal task list from cache", "user_id", f.UserID, "error", err)
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, 0, err
	}
	if err != nil && errors.Is(err, redis.Nil) {
		metrics.CacheMiss("list")
		logger.Debug(ctx, "cache miss for task list", "user_id", f.UserID, "filter", f, "page", p)
	}

	tasks, total, err := r.dbRepo.List(ctx, f, p)
	if err != nil {
		return nil, 0, err
	}

	cached = cachedList{
		Items:  tasks,
		Total:  total,
		Limit:  p.Limit,
		Offset: p.Offset,
	}

	bytes, err = json.Marshal(cached)
	if err != nil {
		logger.Warn(ctx, "failed to marshal task list for cache", "user_id", f.UserID, "error", err)
		return tasks, total, nil
	}
	status := r.rdb.Set(ctx, cacheKey, bytes, r.ttl)
	if status.Err() != nil {
		logger.Warn(ctx, "failed to set task list in cache", "user_id", f.UserID, "error", status.Err())
	}

	return tasks, total, nil
}

func (r *cachedTaskRepository) Create(ctx context.Context, task Task) (Task, error) {
	task, err := r.dbRepo.Create(ctx, task)
	if err != nil {
		return Task{}, err
	}

	versionKey := userVersionCacheKey(task.UserID)
	err = r.rdb.Incr(ctx, versionKey).Err()
	if err != nil {
		logger.Warn(ctx, "failed to increment user version in cache", "user_id", task.UserID, "error", err)
	}

	err = r.rdb.Del(ctx, taskCacheKey(task.ID)).Err()
	if err != nil {
		logger.Warn(ctx, "failed to delete task cache after creation", "task_id", task.ID, "error", err)
	}

	return task, nil
}

func (r *cachedTaskRepository) Update(ctx context.Context, task Task) (Task, error) {
	task, err := r.dbRepo.Update(ctx, task)
	if err != nil {
		return Task{}, err
	}

	versionKey := userVersionCacheKey(task.UserID)
	err = r.rdb.Incr(ctx, versionKey).Err()
	if err != nil {
		logger.Warn(ctx, "failed to increment user version in cache", "user_id", task.UserID, "error", err)
	}

	err = r.rdb.Del(ctx, taskCacheKey(task.ID)).Err()
	if err != nil {
		logger.Warn(ctx, "failed to delete task cache after update", "task_id", task.ID, "error", err)
	}

	return task, nil
}

func (r *cachedTaskRepository) Delete(ctx context.Context, id int64) error {
	task, err := r.dbRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	err = r.dbRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	versionKey := userVersionCacheKey(task.UserID)
	err = r.rdb.Incr(ctx, versionKey).Err()
	if err != nil {
		logger.Warn(ctx, "failed to increment user version in cache", "user_id", task.UserID, "error", err)
	}

	err = r.rdb.Del(ctx, taskCacheKey(id)).Err()
	if err != nil {
		logger.Warn(ctx, "failed to delete task cache after deletion", "task_id", id, "error", err)
	}

	return nil
}
