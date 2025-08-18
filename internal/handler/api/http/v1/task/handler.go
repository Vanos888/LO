package task

import (
	"LO/internal/domain"
	"LO/internal/handler/api"
	"LO/pkb/router"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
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

func (t *TaskApi) getTasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET method is allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var request struct {
		Status domain.TaskStatus `json:"status"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	if request.Status == 0 {
		http.Error(w, "Status is required", http.StatusBadRequest)
		return
	}

	tasks, err := t.TaskService.GetAllTaskByStatus(r.Context(), request.Status)
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GetTasksResponse{Tasks: tasks})
}

func (t *TaskApi) getTaskByIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET method is allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var request struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	if request.ID == 0 {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	task, err := t.TaskService.GetTaskByID(r.Context(), request.ID)
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GetTaskByIdResponse{Task: task})
}
