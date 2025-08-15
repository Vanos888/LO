package task

import (
	"LO/internal/domain"
	"LO/internal/handler/api"
	"errors"
)

type GetAllTaskByStatusRequest struct {
	Status domain.TaskStatus `json:"status"`
}

func (req GetAllTaskByStatusRequest) Validate(_ *api.Context) error {
	if req.Status == 0 {
		return errors.New("invalid status")
	}
	return nil
}

type GetAllTaskByStatusResponse struct {
	Tasks []domain.Task `json:"tasks"`
}

func (t *TaskApi) GetAllTaskByStatus(ctx *api.Context, req *GetAllTaskByStatusRequest) (*GetAllTaskByStatusResponse, error) {
	tasks, err := t.TaskService.GetAllTaskByStatus(ctx, req.Status)
	if err != nil {
		return nil, err
	}
	resp := &GetAllTaskByStatusResponse{}

	for _, task := range tasks {
		resp.Tasks = append(resp.Tasks, domain.Task{
			ID:     task.ID,
			Status: task.Status,
		})
	}
	return resp, nil
}
