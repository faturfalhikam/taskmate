package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ─── Repository Interfaces ────────────────────────────────────────────────────

// TaskRepository handles persistence of tasks.
type TaskRepository interface {
	Create(ctx context.Context, input CreateTaskInput) (*Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Task, error)
	List(ctx context.Context, limit, offset int32) ([]*Task, error)
	ListByStatus(ctx context.Context, status TaskStatus) ([]*Task, error)
	ListDueToday(ctx context.Context, from, to time.Time) ([]*Task, error)
	ListOverdue(ctx context.Context, before time.Time) ([]*Task, error)
	ListDueThisWeek(ctx context.Context, from, to time.Time) ([]*Task, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status TaskStatus) (*Task, error)
	Update(ctx context.Context, id uuid.UUID, input UpdateTaskInput) (*Task, error)
	Delete(ctx context.Context, id uuid.UUID) error
	CountByStatus(ctx context.Context) ([]StatusCount, error)
	CountDoneThisWeek(ctx context.Context, from, to time.Time) (int64, error)
}

// MessageRepository handles persistence of WhatsApp messages.
type MessageRepository interface {
	Create(ctx context.Context, msg *Message) (*Message, error)
	GetByMessageID(ctx context.Context, messageID string) (*Message, error)
	ListByChatID(ctx context.Context, chatID string, limit, offset int32) ([]*Message, error)
}

// ReminderRepository handles persistence of reminders.
type ReminderRepository interface {
	Create(ctx context.Context, taskID uuid.UUID, nextReminder *time.Time) (*Reminder, error)
	GetByTaskID(ctx context.Context, taskID uuid.UUID) (*Reminder, error)
	ListDue(ctx context.Context, before time.Time) ([]*DueReminder, error)
	Update(ctx context.Context, id uuid.UUID, nextReminder, lastReminder *time.Time) (*Reminder, error)
	Deactivate(ctx context.Context, id uuid.UUID) error
	DeactivateByTaskID(ctx context.Context, taskID uuid.UUID) error
}

// ActivityLogRepository handles persistence of activity logs.
type ActivityLogRepository interface {
	Create(ctx context.Context, taskID *uuid.UUID, action string, metadata []byte) (*ActivityLog, error)
	ListByTaskID(ctx context.Context, taskID uuid.UUID) ([]*ActivityLog, error)
}

// SnippetRepository handles persistence of snippets (credentials and notes).
type SnippetRepository interface {
	Create(ctx context.Context, input CreateSnippetInput) (*Snippet, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Snippet, error)
	Search(ctx context.Context, category SnippetCategory, query string) ([]*Snippet, error)
	ListAll(ctx context.Context) ([]*Snippet, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// ChecklistRepository handles persistence of checklists.
type ChecklistRepository interface {
	Create(ctx context.Context, input CreateChecklistInput) (*Checklist, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Checklist, error)
	ListDue(ctx context.Context, day string) ([]*Checklist, error)
	MarkReminded(ctx context.Context, id uuid.UUID) (*Checklist, error)
	Complete(ctx context.Context, id uuid.UUID) (*Checklist, error)
	Deactivate(ctx context.Context, id uuid.UUID) error
}

// SnippetService contains business logic for snippets.
type SnippetService interface {
	Save(ctx context.Context, input CreateSnippetInput) (*Snippet, error)
	Get(ctx context.Context, id uuid.UUID) (*Snippet, error)
	Search(ctx context.Context, category SnippetCategory, query string) ([]*Snippet, error)
	ListAll(ctx context.Context) ([]*Snippet, error)
	Delete(ctx context.Context, id uuid.UUID) error
}


// ─── Service Interfaces ───────────────────────────────────────────────────────

// TaskService contains all business logic for tasks.
type TaskService interface {
	CreateTask(ctx context.Context, input CreateTaskInput) (*Task, error)
	GetTask(ctx context.Context, id uuid.UUID) (*Task, error)
	ListTasks(ctx context.Context, limit, offset int32) ([]*Task, error)
	CompleteTask(ctx context.Context, id uuid.UUID) (*Task, error)
	CancelTask(ctx context.Context, id uuid.UUID) (*Task, error)
	DeleteTask(ctx context.Context, id uuid.UUID) error
	EditTask(ctx context.Context, id uuid.UUID, input UpdateTaskInput) (*Task, error)
	GetSummary(ctx context.Context) (*TaskSummary, error)
	GetTodayTasks(ctx context.Context) ([]*Task, error)
	GetWeekTasks(ctx context.Context) ([]*Task, error)
	GetOverdueTasks(ctx context.Context) ([]*Task, error)
	GetPendingTasks(ctx context.Context) ([]*Task, error)
}

// MessageService contains business logic for incoming messages.
type MessageService interface {
	ProcessIncoming(ctx context.Context, msg *Message) error
	SaveMessage(ctx context.Context, msg *Message) (*Message, error)
}

// ReminderService manages reminder lifecycle.
type ReminderService interface {
	CreateForTask(ctx context.Context, task *Task) error
	ProcessDue(ctx context.Context) error
	DeactivateForTask(ctx context.Context, taskID uuid.UUID) error
}

// ChecklistService manages checklist lifecycle.
type ChecklistService interface {
	CreateChecklist(ctx context.Context, input CreateChecklistInput) (*Checklist, error)
	GetChecklist(ctx context.Context, id uuid.UUID) (*Checklist, error)
	ProcessDue(ctx context.Context) error
	CompleteChecklist(ctx context.Context, id uuid.UUID) (*Checklist, error)
}

// NotificationService sends notifications to users.
type NotificationService interface {
	SendDailyBriefing(ctx context.Context) error
	SendAfternoonReminder(ctx context.Context) error
	SendEndOfDaySummary(ctx context.Context) error
	SendMessage(ctx context.Context, text string) error
}

// ─── AI-Ready Interfaces (not implemented yet) ─────────────────────────────────

// TaskParser parses natural language into structured task input.
// To be implemented with OpenAI / Ollama in the future.
type TaskParser interface {
	Parse(ctx context.Context, text string) (*CreateTaskInput, error)
}

// ReminderAdvisor suggests optimal reminder times for a task.
// To be implemented with OpenAI / Ollama in the future.
type ReminderAdvisor interface {
	Suggest(ctx context.Context, task *Task) (*time.Time, error)
}

// ─── Gateway Interfaces ───────────────────────────────────────────────────────

// WhatsAppGateway defines the contract for sending WhatsApp messages.
type WhatsAppGateway interface {
	SendMessage(ctx context.Context, chatID, text string) error
}

// ─── Supporting domain types ──────────────────────────────────────────────────

// DueReminder is a join of reminder + task fields used by the reminder worker.
type DueReminder struct {
	Reminder
	TaskTitle    string
	TaskPriority TaskPriority
	TaskDueAt    *time.Time
	TaskStatus   TaskStatus
}
