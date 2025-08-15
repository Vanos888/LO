package task

import (
	"LO/internal/domain"
	"LO/internal/handler/api"
	"errors"
)

type CreateTaskRequest struct {
	Status domain.TaskStatus `json:"status"`
}

func (req CreateTaskRequest) Validate(_ *api.Context) error {
	if req.Status == 0 {
		return errors.New("invalid status")
	}
	return nil
}

type CreateTaskResponse struct {
	ID int `json:"id"`
}

func (t *TaskApi) CreateTask(ctx *api.Context, req *CreateTaskRequest) (*CreateTaskResponse, error) {
	id, err := t.TaskService.CreateTask(ctx, req.Status)
	if err != nil {
		return nil, err
	}
	return &CreateTaskResponse{ID: id}, nil
}
