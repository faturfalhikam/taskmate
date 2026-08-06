package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/pkg/timeutil"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type taskService struct {
	taskRepo    domain.TaskRepository
	reminderSvc domain.ReminderService
	logRepo     domain.ActivityLogRepository
	loc         *time.Location
	log         *zap.Logger
}

// NewTaskService creates a new TaskService.
func NewTaskService(
	taskRepo domain.TaskRepository,
	reminderSvc domain.ReminderService,
	logRepo domain.ActivityLogRepository,
	loc *time.Location,
	log *zap.Logger,
) domain.TaskService {
	return &taskService{
		taskRepo:    taskRepo,
		reminderSvc: reminderSvc,
		logRepo:     logRepo,
		loc:         loc,
		log:         log,
	}
}

func (s *taskService) CreateTask(ctx context.Context, input domain.CreateTaskInput) (*domain.Task, error) {
	task, err := s.taskRepo.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("taskService.CreateTask: %w", err)
	}

	// Create reminder if task has a due date
	if task.DueAt != nil {
		if err := s.reminderSvc.CreateForTask(ctx, task); err != nil {
			s.log.Warn("taskService: failed to create reminder", zap.Error(err), zap.String("task_id", task.ID.String()))
		}
	}

	// Log activity
	s.logActivity(ctx, &task.ID, "TASK_CREATED", map[string]interface{}{
		"title":    task.Title,
		"priority": task.Priority,
		"source":   task.Source,
	})

	s.log.Info("task created", zap.String("id", task.ID.String()), zap.String("title", task.Title))
	return task, nil
}

func (s *taskService) GetTask(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	return s.taskRepo.GetByID(ctx, id)
}

func (s *taskService) ListTasks(ctx context.Context, limit, offset int32) ([]*domain.Task, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.taskRepo.List(ctx, limit, offset)
}

func (s *taskService) CompleteTask(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	task, err := s.taskRepo.UpdateStatus(ctx, id, domain.TaskStatusDone)
	if err != nil {
		return nil, fmt.Errorf("taskService.CompleteTask: %w", err)
	}

	// Deactivate reminders
	_ = s.reminderSvc.DeactivateForTask(ctx, id)

	s.logActivity(ctx, &id, "TASK_COMPLETED", nil)
	s.log.Info("task completed", zap.String("id", id.String()))
	return task, nil
}

func (s *taskService) CancelTask(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	task, err := s.taskRepo.UpdateStatus(ctx, id, domain.TaskStatusCancelled)
	if err != nil {
		return nil, fmt.Errorf("taskService.CancelTask: %w", err)
	}
	_ = s.reminderSvc.DeactivateForTask(ctx, id)
	s.logActivity(ctx, &id, "TASK_CANCELLED", nil)
	return task, nil
}

func (s *taskService) DeleteTask(ctx context.Context, id uuid.UUID) error {
	if err := s.taskRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("taskService.DeleteTask: %w", err)
	}
	s.logActivity(ctx, &id, "TASK_DELETED", nil)
	return nil
}

func (s *taskService) EditTask(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error) {
	task, err := s.taskRepo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("taskService.EditTask: %w", err)
	}
	s.logActivity(ctx, &id, "TASK_UPDATED", map[string]interface{}{
		"title":    task.Title,
		"priority": task.Priority,
	})
	return task, nil
}

func (s *taskService) GetSummary(ctx context.Context) (*domain.TaskSummary, error) {
	now := time.Now().In(s.loc)

	todayStart, todayEnd := timeutil.TodayRange(s.loc)
	weekStart, weekEnd := timeutil.WeekRange(s.loc)

	todayTasks, err := s.taskRepo.ListDueToday(ctx, todayStart, todayEnd)
	if err != nil {
		return nil, err
	}

	overdueTasks, err := s.taskRepo.ListOverdue(ctx, now)
	if err != nil {
		return nil, err
	}

	doneWeek, err := s.taskRepo.CountDoneThisWeek(ctx, weekStart, weekEnd)
	if err != nil {
		return nil, err
	}

	counts, err := s.taskRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}

	var active int64
	for _, c := range counts {
		if c.Status != domain.TaskStatusDone && c.Status != domain.TaskStatusCancelled {
			active += c.Count
		}
	}

	return &domain.TaskSummary{
		Active:   active,
		Overdue:  int64(len(overdueTasks)),
		DoneWeek: doneWeek,
		Today:    todayTasks,
	}, nil
}

func (s *taskService) GetTodayTasks(ctx context.Context) ([]*domain.Task, error) {
	start, end := timeutil.TodayRange(s.loc)
	return s.taskRepo.ListDueToday(ctx, start, end)
}

func (s *taskService) GetWeekTasks(ctx context.Context) ([]*domain.Task, error) {
	start, end := timeutil.WeekRange(s.loc)
	return s.taskRepo.ListDueThisWeek(ctx, start, end)
}

func (s *taskService) GetOverdueTasks(ctx context.Context) ([]*domain.Task, error) {
	now := time.Now().In(s.loc)
	return s.taskRepo.ListOverdue(ctx, now)
}

// GetPendingTasks returns all tasks that are not yet done or cancelled.
func (s *taskService) GetPendingTasks(ctx context.Context) ([]*domain.Task, error) {
	statuses := []domain.TaskStatus{
		domain.TaskStatusTodo,
		domain.TaskStatusInProgress,
		domain.TaskStatusWaiting,
	}

	var result []*domain.Task
	for _, status := range statuses {
		tasks, err := s.taskRepo.ListByStatus(ctx, status)
		if err != nil {
			return nil, fmt.Errorf("taskService.GetPendingTasks: %w", err)
		}
		result = append(result, tasks...)
	}
	return result, nil
}


func (s *taskService) logActivity(ctx context.Context, taskID *uuid.UUID, action string, meta map[string]interface{}) {
	var raw []byte
	if meta != nil {
		raw, _ = json.Marshal(meta)
	}
	if _, err := s.logRepo.Create(ctx, taskID, action, raw); err != nil {
		s.log.Warn("failed to log activity", zap.Error(err), zap.String("action", action))
	}
}
