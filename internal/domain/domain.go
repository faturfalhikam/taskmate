package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ─── Enums ────────────────────────────────────────────────────────────────────

type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "TODO"
	TaskStatusInProgress TaskStatus = "IN_PROGRESS"
	TaskStatusWaiting    TaskStatus = "WAITING"
	TaskStatusDone       TaskStatus = "DONE"
	TaskStatusCancelled  TaskStatus = "CANCELLED"
)

func (s TaskStatus) String() string { return string(s) }

func (s TaskStatus) Emoji() string {
	switch s {
	case TaskStatusTodo:
		return "📌"
	case TaskStatusInProgress:
		return "🔄"
	case TaskStatusWaiting:
		return "⏳"
	case TaskStatusDone:
		return "✅"
	case TaskStatusCancelled:
		return "❌"
	default:
		return "❓"
	}
}

type TaskPriority string

const (
	TaskPriorityLow      TaskPriority = "LOW"
	TaskPriorityMedium   TaskPriority = "MEDIUM"
	TaskPriorityHigh     TaskPriority = "HIGH"
	TaskPriorityCritical TaskPriority = "CRITICAL"
)

func (p TaskPriority) String() string { return string(p) }

func (p TaskPriority) Emoji() string {
	switch p {
	case TaskPriorityLow:
		return "🟢"
	case TaskPriorityMedium:
		return "🟠"
	case TaskPriorityHigh:
		return "🔴"
	case TaskPriorityCritical:
		return "🚨"
	default:
		return "⚪"
	}
}

type TaskSource string

const (
	TaskSourceWhatsApp TaskSource = "WHATSAPP"
	TaskSourceAI       TaskSource = "AI"
	TaskSourceSystem   TaskSource = "SYSTEM"
)

func (s TaskSource) String() string { return string(s) }

type MessageType string

const (
	MessageTypeText     MessageType = "text"
	MessageTypeImage    MessageType = "image"
	MessageTypeVideo    MessageType = "video"
	MessageTypeAudio    MessageType = "audio"
	MessageTypeDocument MessageType = "document"
	MessageTypeSticker  MessageType = "sticker"
	MessageTypeOther    MessageType = "other"
)

func (t MessageType) String() string { return string(t) }

// ─── Entities ─────────────────────────────────────────────────────────────────

type Task struct {
	ID          uuid.UUID    `json:"id"`
	Title       string       `json:"title"`
	Description *string      `json:"description,omitempty"`
	Priority    TaskPriority `json:"priority"`
	Status      TaskStatus   `json:"status"`
	Source      TaskSource   `json:"source"`
	DueAt       *time.Time   `json:"due_at,omitempty"`
	CompletedAt *time.Time   `json:"completed_at,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type Message struct {
	ID        uuid.UUID       `json:"id"`
	MessageID string          `json:"message_id"`
	ChatID    string          `json:"chat_id"`
	Sender    string          `json:"sender"`
	Text      *string         `json:"text,omitempty"`
	Type      MessageType     `json:"type"`
	CreatedAt time.Time       `json:"created_at"`
	RawJSON   json.RawMessage `json:"raw_json,omitempty"`
}

type Reminder struct {
	ID            uuid.UUID  `json:"id"`
	TaskID        uuid.UUID  `json:"task_id"`
	NextReminder  *time.Time `json:"next_reminder,omitempty"`
	LastReminder  *time.Time `json:"last_reminder,omitempty"`
	ReminderCount int32      `json:"reminder_count"`
	IsActive      bool       `json:"is_active"`
}

type ActivityLog struct {
	ID        uuid.UUID       `json:"id"`
	TaskID    *uuid.UUID      `json:"task_id,omitempty"`
	Action    string          `json:"action"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

type Checklist struct {
	ID                uuid.UUID  `json:"id"`
	Title             string     `json:"title"`
	DayOfWeek         string     `json:"day_of_week"`
	ExecuteTime       time.Time  `json:"execute_time"`
	ReminderOffset    int32      `json:"reminder_offset"`
	LastRemindedDate  *time.Time `json:"last_reminded_date,omitempty"`
	LastCompletedDate *time.Time `json:"last_completed_date,omitempty"`
	IsActive          bool       `json:"is_active"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// ─── Value Objects / DTOs ─────────────────────────────────────────────────────

type CreateTaskInput struct {
	Title       string
	Description *string
	Priority    TaskPriority
	Source      TaskSource
	DueAt       *time.Time
}

type CreateChecklistInput struct {
	Title          string
	DayOfWeek      string
	ExecuteTime    time.Time
	ReminderOffset int32
}

type UpdateTaskInput struct {
	Title       string
	Description *string
	Priority    TaskPriority
	DueAt       *time.Time
}

type TaskSummary struct {
	Active   int64
	Overdue  int64
	DoneWeek int64
	Today    []*Task
}

type StatusCount struct {
	Status TaskStatus
	Count  int64
}

// ─── Snippet ─────────────────────────────────────────────────────────────────

type SnippetCategory string

const (
	SnippetCategoryCredential SnippetCategory = "credential"
	SnippetCategoryNote       SnippetCategory = "note"
)

func (c SnippetCategory) String() string { return string(c) }

type Snippet struct {
	ID        uuid.UUID       `json:"id"`
	Category  SnippetCategory `json:"category"`
	Title     string          `json:"title"`
	Content   string          `json:"content"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type CreateSnippetInput struct {
	Category SnippetCategory
	Title    string
	Content  string
}
