package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/internal/service"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ─── Mocks ────────────────────────────────────────────────────────────────────

type mockTaskRepo struct {
	tasks  map[uuid.UUID]*domain.Task
	counts []domain.StatusCount
}

func newMockTaskRepo() *mockTaskRepo {
	return &mockTaskRepo{tasks: make(map[uuid.UUID]*domain.Task)}
}

func (m *mockTaskRepo) Create(_ context.Context, input domain.CreateTaskInput) (*domain.Task, error) {
	t := &domain.Task{
		ID:        uuid.New(),
		Title:     input.Title,
		Priority:  input.Priority,
		Status:    domain.TaskStatusTodo,
		Source:    input.Source,
		DueAt:     input.DueAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	m.tasks[t.ID] = t
	return t, nil
}

func (m *mockTaskRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return t, nil
}

func (m *mockTaskRepo) List(_ context.Context, _, _ int32) ([]*domain.Task, error) {
	var out []*domain.Task
	for _, t := range m.tasks {
		out = append(out, t)
	}
	return out, nil
}

func (m *mockTaskRepo) ListByStatus(_ context.Context, status domain.TaskStatus) ([]*domain.Task, error) {
	var out []*domain.Task
	for _, t := range m.tasks {
		if t.Status == status {
			out = append(out, t)
		}
	}
	return out, nil
}

func (m *mockTaskRepo) ListDueToday(_ context.Context, from, to time.Time) ([]*domain.Task, error) {
	var out []*domain.Task
	for _, t := range m.tasks {
		if t.DueAt != nil && !t.DueAt.Before(from) && t.DueAt.Before(to) {
			out = append(out, t)
		}
	}
	return out, nil
}

func (m *mockTaskRepo) ListOverdue(_ context.Context, before time.Time) ([]*domain.Task, error) {
	var out []*domain.Task
	for _, t := range m.tasks {
		if t.DueAt != nil && t.DueAt.Before(before) && t.Status != domain.TaskStatusDone {
			out = append(out, t)
		}
	}
	return out, nil
}

func (m *mockTaskRepo) ListDueThisWeek(_ context.Context, from, to time.Time) ([]*domain.Task, error) {
	return m.ListDueToday(context.Background(), from, to)
}

func (m *mockTaskRepo) UpdateStatus(_ context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, errors.New("not found")
	}
	t.Status = status
	return t, nil
}

func (m *mockTaskRepo) Update(_ context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, errors.New("not found")
	}
	t.Title = input.Title
	t.Priority = input.Priority
	return t, nil
}

func (m *mockTaskRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.tasks[id]; !ok {
		return errors.New("not found")
	}
	delete(m.tasks, id)
	return nil
}

func (m *mockTaskRepo) CountByStatus(_ context.Context) ([]domain.StatusCount, error) {
	return m.counts, nil
}

func (m *mockTaskRepo) CountDoneThisWeek(_ context.Context, _, _ time.Time) (int64, error) {
	return 0, nil
}

type mockReminderSvc struct {
	created bool
}

func (m *mockReminderSvc) CreateForTask(_ context.Context, _ *domain.Task) error {
	m.created = true
	return nil
}

func (m *mockReminderSvc) ProcessDue(_ context.Context) error { return nil }

func (m *mockReminderSvc) DeactivateForTask(_ context.Context, _ uuid.UUID) error { return nil }

type mockActivityLogRepo struct{}

func (m *mockActivityLogRepo) Create(_ context.Context, _ *uuid.UUID, _ string, _ []byte) (*domain.ActivityLog, error) {
	return &domain.ActivityLog{}, nil
}

func (m *mockActivityLogRepo) ListByTaskID(_ context.Context, _ uuid.UUID) ([]*domain.ActivityLog, error) {
	return nil, nil
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func newTestTaskService() (domain.TaskService, *mockTaskRepo, *mockReminderSvc) {
	repo := newMockTaskRepo()
	reminderSvc := &mockReminderSvc{}
	logRepo := &mockActivityLogRepo{}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	log := zap.NewNop()

	svc := service.NewTaskService(repo, reminderSvc, logRepo, loc, log)
	return svc, repo, reminderSvc
}

func TestTaskService_CreateTask(t *testing.T) {
	svc, _, reminderSvc := newTestTaskService()

	dueAt := time.Now().Add(2 * time.Hour)
	input := domain.CreateTaskInput{
		Title:    "Deploy Checkout",
		Priority: domain.TaskPriorityHigh,
		Source:   domain.TaskSourceWhatsApp,
		DueAt:    &dueAt,
	}

	task, err := svc.CreateTask(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if task.Title != input.Title {
		t.Errorf("expected title %q, got %q", input.Title, task.Title)
	}
	if task.Priority != input.Priority {
		t.Errorf("expected priority %s, got %s", input.Priority, task.Priority)
	}
	if task.Status != domain.TaskStatusTodo {
		t.Errorf("expected status TODO, got %s", task.Status)
	}
	if !reminderSvc.created {
		t.Error("expected reminder to be created for task with due date")
	}
}

func TestTaskService_CreateTask_NoDueDate_NoReminder(t *testing.T) {
	svc, _, reminderSvc := newTestTaskService()

	input := domain.CreateTaskInput{
		Title:    "Task without due date",
		Priority: domain.TaskPriorityLow,
		Source:   domain.TaskSourceWhatsApp,
	}

	_, err := svc.CreateTask(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if reminderSvc.created {
		t.Error("expected NO reminder for task without due date")
	}
}

func TestTaskService_CompleteTask(t *testing.T) {
	svc, repo, _ := newTestTaskService()

	// First create a task
	input := domain.CreateTaskInput{Title: "Test Task", Priority: domain.TaskPriorityMedium, Source: domain.TaskSourceSystem}
	task, _ := svc.CreateTask(context.Background(), input)

	// Check task exists in repo
	if _, ok := repo.tasks[task.ID]; !ok {
		t.Fatal("task not found in repo")
	}

	// Complete it
	updated, err := svc.CompleteTask(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if updated.Status != domain.TaskStatusDone {
		t.Errorf("expected status DONE, got %s", updated.Status)
	}
}

func TestTaskService_DeleteTask(t *testing.T) {
	svc, repo, _ := newTestTaskService()

	input := domain.CreateTaskInput{Title: "To Be Deleted", Priority: domain.TaskPriorityLow, Source: domain.TaskSourceSystem}
	task, _ := svc.CreateTask(context.Background(), input)

	err := svc.DeleteTask(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if _, ok := repo.tasks[task.ID]; ok {
		t.Error("task should have been deleted from repo")
	}
}

func TestTaskService_GetTask_NotFound(t *testing.T) {
	svc, _, _ := newTestTaskService()

	_, err := svc.GetTask(context.Background(), uuid.New())
	if err == nil {
		t.Error("expected error for nonexistent task")
	}
}

func TestTaskService_GetSummary(t *testing.T) {
	svc, repo, _ := newTestTaskService()

	// Populate with a few tasks
	repo.counts = []domain.StatusCount{
		{Status: domain.TaskStatusTodo, Count: 3},
		{Status: domain.TaskStatusDone, Count: 2},
	}

	summary, err := svc.GetSummary(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if summary.Active != 3 {
		t.Errorf("expected 3 active tasks, got %d", summary.Active)
	}
}
