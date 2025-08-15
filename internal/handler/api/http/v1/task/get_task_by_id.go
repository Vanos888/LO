package task

import (
	"LO/internal/domain"
	"LO/internal/handler/api"
	"errors"
)

type GetTaskByIdRequest struct {
	ID int `json:"id"`
}

func (req GetTaskByIdRequest) Validate(_ *api.Context) error {
	if req.ID == 0 {
		return errors.New("invalid ID")
	}
	return nil
}

type GetTaskByIdResponse struct {
	Task domain.Task `json:"task"`
}

func (t *TaskApi) GetTaskById(ctx *api.Context, req *GetTaskByIdRequest) (*GetTaskByIdResponse, error) {
	task, err := t.TaskService.GetTaskByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	resp := GetTaskByIdResponse{
		Task: task,
	}
	return &resp, nil
}
