package worker_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/internal/worker"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ─── Mocks ────────────────────────────────────────────────────────────────────

type mockReminderSvc struct {
	mu          sync.Mutex
	processCalls int
}

func (m *mockReminderSvc) CreateForTask(_ context.Context, _ *domain.Task) error { return nil }
func (m *mockReminderSvc) ProcessDue(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.processCalls++
	return nil
}
func (m *mockReminderSvc) DeactivateForTask(_ context.Context, _ uuid.UUID) error { return nil }

type mockTaskRepo struct {
	tasks []*domain.Task
}

func (m *mockTaskRepo) Create(_ context.Context, input domain.CreateTaskInput) (*domain.Task, error) {
	return &domain.Task{}, nil
}
func (m *mockTaskRepo) GetByID(_ context.Context, _ uuid.UUID) (*domain.Task, error) {
	return nil, nil
}
func (m *mockTaskRepo) List(_ context.Context, _, _ int32) ([]*domain.Task, error) {
	return m.tasks, nil
}
func (m *mockTaskRepo) ListByStatus(_ context.Context, _ domain.TaskStatus) ([]*domain.Task, error) {
	return nil, nil
}
func (m *mockTaskRepo) ListDueToday(_ context.Context, _, _ time.Time) ([]*domain.Task, error) {
	return m.tasks, nil
}
func (m *mockTaskRepo) ListOverdue(_ context.Context, _ time.Time) ([]*domain.Task, error) {
	return nil, nil
}
func (m *mockTaskRepo) ListDueThisWeek(_ context.Context, _, _ time.Time) ([]*domain.Task, error) {
	return nil, nil
}
func (m *mockTaskRepo) UpdateStatus(_ context.Context, _ uuid.UUID, _ domain.TaskStatus) (*domain.Task, error) {
	return &domain.Task{}, nil
}
func (m *mockTaskRepo) Update(_ context.Context, _ uuid.UUID, _ domain.UpdateTaskInput) (*domain.Task, error) {
	return &domain.Task{}, nil
}
func (m *mockTaskRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (m *mockTaskRepo) CountByStatus(_ context.Context) ([]domain.StatusCount, error) {
	return nil, nil
}
func (m *mockTaskRepo) CountDoneThisWeek(_ context.Context, _, _ time.Time) (int64, error) {
	return 0, nil
}

type mockChecklistRepo struct{}

func (m *mockChecklistRepo) Create(_ context.Context, _ domain.CreateChecklistInput) (*domain.Checklist, error) {
	return nil, nil
}
func (m *mockChecklistRepo) GetByID(_ context.Context, _ uuid.UUID) (*domain.Checklist, error) {
	return nil, nil
}
func (m *mockChecklistRepo) ListDue(_ context.Context, _ string) ([]*domain.Checklist, error) {
	return nil, nil
}
func (m *mockChecklistRepo) MarkReminded(_ context.Context, _ uuid.UUID) (*domain.Checklist, error) {
	return nil, nil
}
func (m *mockChecklistRepo) Complete(_ context.Context, _ uuid.UUID) (*domain.Checklist, error) {
	return nil, nil
}
func (m *mockChecklistRepo) Deactivate(_ context.Context, _ uuid.UUID) error { return nil }

type mockGateway struct {
	mu       sync.Mutex
	messages []string
}

func (m *mockGateway) SendMessage(_ context.Context, _, text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, text)
	return nil
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func TestReminderWorker_StartsAndStops(t *testing.T) {
	reminderSvc := &mockReminderSvc{}
	taskRepo := &mockTaskRepo{}
	gateway := &mockGateway{}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	log := zap.NewNop()

	w := worker.New(reminderSvc, taskRepo, &mockChecklistRepo{}, gateway, "group@g.us", loc, 100*time.Millisecond, log)

	go w.Start()
	time.Sleep(350 * time.Millisecond)
	w.Stop()

	reminderSvc.mu.Lock()
	calls := reminderSvc.processCalls
	reminderSvc.mu.Unlock()

	// Should have processed at least 2-3 times in 350ms with 100ms interval
	if calls < 2 {
		t.Errorf("expected at least 2 ProcessDue calls, got %d", calls)
	}
}

func TestReminderWorker_SendsNotificationFor30MinDueTask(t *testing.T) {
	reminderSvc := &mockReminderSvc{}
	gateway := &mockGateway{}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	log := zap.NewNop()

	// Create a task due in exactly 30 minutes
	dueAt := time.Now().Add(30 * time.Minute)
	taskID := uuid.New()
	taskRepo := &mockTaskRepo{
		tasks: []*domain.Task{
			{
				ID:       taskID,
				Title:    "Deploy to production",
				Priority: domain.TaskPriorityHigh,
				Status:   domain.TaskStatusTodo,
				DueAt:    &dueAt,
			},
		},
	}

	w := worker.New(reminderSvc, taskRepo, &mockChecklistRepo{}, gateway, "group@g.us", loc, 50*time.Millisecond, log)

	go w.Start()
	time.Sleep(200 * time.Millisecond)
	w.Stop()

	gateway.mu.Lock()
	msgCount := len(gateway.messages)
	gateway.mu.Unlock()

	if msgCount == 0 {
		t.Error("expected at least one notification message to be sent for task due in 30min")
	}
}
