package task

import (
	"LO/internal/domain"
	"LO/internal/handler/api"
	"LO/pkb/router"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"path"
	"strconv"
)

type ITaskService interface {
	CreateTask(ctx context.Context, status domain.TaskStatus) (int, error)
	GetTaskByID(ctx context.Context, taskID int) (domain.Task, error)
	GetAllTaskByStatus(ctx context.Context, status domain.TaskStatus) ([]domain.Task, error)
}

var _ router.Registrable = (*TaskApi)(nil)

type TaskApi struct {
	TaskService ITaskService
	log         *log.Logger
}

func NewTaskApi(taskService ITaskService, log *log.Logger) *TaskApi {
	return &TaskApi{
		TaskService: taskService,
		log:         log,
	}
}
func (t *TaskApi) Register(r *router.Router) {
	r.Mux.HandleFunc("/create", t.createTaskHandler)
	r.Mux.HandleFunc("/get-tasks", t.getTasksHandler)
	r.Mux.HandleFunc("/get-task-by-id", t.getTaskByIDHandler)

}

func (t *TaskApi) createTaskHandler(w http.ResponseWriter, r *http.Request) {
	baseCtx, cancel := context.WithCancel(r.Context())
	defer cancel()

	apiCtx := api.NewContext(baseCtx, w, r)
	apiCtx.SetCancellableCtx(baseCtx, cancel)

	var req CreateTaskRequest
	if err := apiCtx.Decode(&req); err != nil {
		t.log.Printf("Validation failed: %v", err)
		_ = apiCtx.WriteResponse(http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	resp, err := t.CreateTask(apiCtx, &req)
	if err != nil {
		t.log.Printf("CreateTask failed: %v", err)
		_ = apiCtx.WriteResponse(http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	_ = apiCtx.WriteResponse(http.StatusOK, resp)
}

type GetTasksRequest struct {
	Status domain.TaskStatus `json:"status" form:"status"` // form - для query-параметров
}

type GetTasksResponse struct {
	Tasks []domain.Task `json:"tasks"`
}

func (t *TaskApi) getTasksHandler(w http.ResponseWriter, r *http.Request) {
	var req GetTasksRequest
	if err := r.ParseForm(); err != nil {
		t.log.Printf("Failed to parse query: %v", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	statusStr := r.Form.Get("status")
	if statusStr != "" {
		status, err := strconv.Atoi(statusStr) // Конвертируем строку в число
		if err != nil {
			http.Error(w, "Invalid status", http.StatusBadRequest)
			return
		}
		req.Status = domain.TaskStatus(status)
	}

	tasks, err := t.TaskService.GetAllTaskByStatus(r.Context(), req.Status)
	if err != nil {
		t.log.Printf("GetAllTaskByStatus failed: %v", err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GetTasksResponse{Tasks: tasks})
}

type GetTaskByIDResponse struct {
	Task domain.Task `json:"task"`
}

func (t *TaskApi) getTaskByIDHandler(w http.ResponseWriter, r *http.Request) {

	taskIDStr := path.Base(r.URL.Path)

	taskID, err := strconv.Atoi(taskIDStr)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	task, err := t.TaskService.GetTaskByID(r.Context(), taskID)
	if err != nil {
		t.log.Printf("GetTaskByID failed: %v", err)
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GetTaskByIDResponse{Task: task})
}
