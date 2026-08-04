package handler

import (
	"net/http"
	"strconv"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// TaskHandler handles REST API task endpoints.
type TaskHandler struct {
	taskSvc domain.TaskService
	log     *zap.Logger
}

func NewTaskHandler(taskSvc domain.TaskService, log *zap.Logger) *TaskHandler {
	return &TaskHandler{taskSvc: taskSvc, log: log}
}

// List GET /tasks
func (h *TaskHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	tasks, err := h.taskSvc.ListTasks(c.Request.Context(), int32(limit), int32(offset))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, tasks)
}

// Get GET /tasks/:id
func (h *TaskHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}

	task, err := h.taskSvc.GetTask(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, task)
}

// Create POST /tasks
func (h *TaskHandler) Create(c *gin.Context) {
	var req struct {
		Title       string              `json:"title" binding:"required"`
		Description *string             `json:"description"`
		Priority    domain.TaskPriority `json:"priority"`
		Source      domain.TaskSource   `json:"source"`
		DueAt       *string             `json:"due_at"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	input := domain.CreateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		Source:      req.Source,
	}

	if input.Priority == "" {
		input.Priority = domain.TaskPriorityMedium
	}
	if input.Source == "" {
		input.Source = domain.TaskSourceSystem
	}

	task, err := h.taskSvc.CreateTask(c.Request.Context(), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, task)
}

// Update PATCH /tasks/:id
func (h *TaskHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}

	var req struct {
		Title       string              `json:"title"`
		Description *string             `json:"description"`
		Priority    domain.TaskPriority `json:"priority"`
		Status      domain.TaskStatus   `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	ctx := c.Request.Context()

	// If status is changing, use status update path
	if req.Status != "" {
		task, err := h.taskSvc.GetTask(ctx, id)
		if err != nil {
			response.Error(c, err)
			return
		}
		_ = task

		var updated *domain.Task
		switch req.Status {
		case domain.TaskStatusDone:
			updated, err = h.taskSvc.CompleteTask(ctx, id)
		case domain.TaskStatusCancelled:
			updated, err = h.taskSvc.CancelTask(ctx, id)
		default:
			updated, err = h.taskSvc.EditTask(ctx, id, domain.UpdateTaskInput{
				Title:       req.Title,
				Description: req.Description,
				Priority:    req.Priority,
			})
		}

		if err != nil {
			response.Error(c, err)
			return
		}
		response.OK(c, updated)
		return
	}

	task, err := h.taskSvc.EditTask(ctx, id, domain.UpdateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, task)
}

// Delete DELETE /tasks/:id
func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}

	if err := h.taskSvc.DeleteTask(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Summary GET /summary
func (h *TaskHandler) Summary(c *gin.Context) {
	summary, err := h.taskSvc.GetSummary(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, summary)
}
