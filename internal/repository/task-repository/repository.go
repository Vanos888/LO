package task_repository

import (
	"LO/internal/domain"
	"LO/internal/storage"
	"context"
	"errors"
)

var ErrNotFound = errors.New("task not found")

type TaskRepository struct {
	tStorage *storage.Storage
}

func NewTaskRepository(tStorage *storage.Storage) *TaskRepository {
	return &TaskRepository{
		tStorage: tStorage,
	}
}

func (r *TaskRepository) CreateTask(ctx context.Context, task domain.Task) error {
	r.tStorage.SetTask(task.ID, task)
	return nil
}

func (r *TaskRepository) GetTaskByID(ctx context.Context, taskId int) (domain.Task, error) {
	task, ok := r.tStorage.GetTask(taskId)
	if !ok {
		return domain.Task{}, ErrNotFound
	}
	return task, nil
}

func (r *TaskRepository) GetAllTasksByStatus(ctx context.Context, status domain.TaskStatus) ([]domain.Task, error) {
	tasks, err := r.tStorage.GetTasksByStatus(status)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}
