package task_service

import (
	"LO/internal/domain"
	"context"
	"math/rand"
	"time"
)

type ITaskRepository interface {
	CreateTask(ctx context.Context, task domain.Task) error
	GetTaskByID(ctx context.Context, taskId int) (domain.Task, error)
	GetAllTasksByStatus(ctx context.Context, status domain.TaskStatus) ([]domain.Task, error)
}

type TaskService struct {
	tRepo ITaskRepository
}

func NewTaskService(tRepo ITaskRepository) *TaskService {
	return &TaskService{
		tRepo: tRepo,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, status domain.TaskStatus) (int, error) {
	task := domain.Task{
		ID:     rand.New(rand.NewSource(time.Now().UnixNano())).Int(),
		Status: status,
	}
	err := s.tRepo.CreateTask(ctx, task)
	if err != nil {
		return 0, err
	}
	return task.ID, nil
}

func (s *TaskService) GetTaskByID(ctx context.Context, taskID int) (domain.Task, error) {
	resp := domain.Task{}
	task, err := s.tRepo.GetTaskByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, err
	}
	resp.ID = task.ID
	return resp, nil
}

func (s *TaskService) GetAllTaskByStatus(ctx context.Context, status domain.TaskStatus) ([]domain.Task, error) {
	tasks, err := s.tRepo.GetAllTasksByStatus(ctx, status)
	if err != nil {
		return []domain.Task{}, err
	}
	return tasks, nil
}
