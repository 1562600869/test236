package service

import (
	"crypto/rand"
	"encoding/base64"
	"github-contribution-tracker/internal/model"
	"sync"
	"time"
)

type TaskManager struct {
	tasks map[string]*model.SyncTask
	mu    sync.RWMutex
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks: make(map[string]*model.SyncTask),
	}
}

func generateTaskID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)[:12]
}

func (tm *TaskManager) CreateTask(projectID int64) *model.SyncTask {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	task := &model.SyncTask{
		ID:        generateTaskID(),
		ProjectID: projectID,
		Status:    model.TaskStatusPending,
		Progress:  0,
		Message:   "任务已创建，等待执行",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	tm.tasks[task.ID] = task
	return task
}

func (tm *TaskManager) GetTask(taskID string) (*model.SyncTask, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	task, ok := tm.tasks[taskID]
	return task, ok
}

func (tm *TaskManager) UpdateProgress(taskID string, progress int, message string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if task, ok := tm.tasks[taskID]; ok {
		task.Progress = progress
		task.Message = message
		task.UpdatedAt = time.Now()
	}
}

func (tm *TaskManager) SetStatus(taskID string, status model.TaskStatus, message string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if task, ok := tm.tasks[taskID]; ok {
		task.Status = status
		task.Message = message
		task.UpdatedAt = time.Now()
	}
}

func (tm *TaskManager) SetRunning(taskID string) {
	tm.SetStatus(taskID, model.TaskStatusRunning, "同步任务执行中")
}

func (tm *TaskManager) SetCompleted(taskID string, message string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if task, ok := tm.tasks[taskID]; ok {
		task.Status = model.TaskStatusCompleted
		task.Progress = 100
		task.Message = message
		task.UpdatedAt = time.Now()
	}
}

func (tm *TaskManager) SetFailed(taskID string, message string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if task, ok := tm.tasks[taskID]; ok {
		task.Status = model.TaskStatusFailed
		task.Message = message
		task.UpdatedAt = time.Now()
	}
}
