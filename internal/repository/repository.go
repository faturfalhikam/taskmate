package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	apperrors "github.com/bimasaktiproject/taskmate/pkg/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type taskRepository struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

// NewTaskRepository creates a new TaskRepository backed by PostgreSQL.
func NewTaskRepository(db *pgxpool.Pool, log *zap.Logger) domain.TaskRepository {
	return &taskRepository{db: db, log: log}
}

func (r *taskRepository) Create(ctx context.Context, input domain.CreateTaskInput) (*domain.Task, error) {
	const q = `
		INSERT INTO tasks (title, description, priority, status, source, due_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at`

	row := r.db.QueryRow(ctx, q,
		input.Title,
		input.Description,
		input.Priority,
		domain.TaskStatusTodo,
		input.Source,
		input.DueAt,
	)

	t := &domain.Task{}
	err := row.Scan(&t.ID, &t.Title, &t.Description, &t.Priority, &t.Status, &t.Source,
		&t.DueAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("taskRepo.Create: %w", err)
	}
	return t, nil
}

func (r *taskRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	const q = `SELECT id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at FROM tasks WHERE id = $1`

	t := &domain.Task{}
	err := r.db.QueryRow(ctx, q, id).Scan(
		&t.ID, &t.Title, &t.Description, &t.Priority, &t.Status, &t.Source,
		&t.DueAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("task")
		}
		return nil, fmt.Errorf("taskRepo.GetByID: %w", err)
	}
	return t, nil
}

func (r *taskRepository) List(ctx context.Context, limit, offset int32) ([]*domain.Task, error) {
	const q = `SELECT id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at FROM tasks ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	return r.queryTasks(ctx, q, limit, offset)
}

func (r *taskRepository) ListByStatus(ctx context.Context, status domain.TaskStatus) ([]*domain.Task, error) {
	const q = `SELECT id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at FROM tasks WHERE status = $1 ORDER BY due_at ASC NULLS LAST, priority DESC`
	return r.queryTasks(ctx, q, status)
}

func (r *taskRepository) ListDueToday(ctx context.Context, from, to time.Time) ([]*domain.Task, error) {
	const q = `SELECT id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at FROM tasks WHERE status NOT IN ('DONE','CANCELLED') AND due_at >= $1 AND due_at < $2 ORDER BY due_at ASC, priority DESC`
	return r.queryTasks(ctx, q, from, to)
}

func (r *taskRepository) ListOverdue(ctx context.Context, before time.Time) ([]*domain.Task, error) {
	const q = `SELECT id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at FROM tasks WHERE status NOT IN ('DONE','CANCELLED') AND due_at < $1 ORDER BY due_at ASC, priority DESC`
	return r.queryTasks(ctx, q, before)
}

func (r *taskRepository) ListDueThisWeek(ctx context.Context, from, to time.Time) ([]*domain.Task, error) {
	const q = `SELECT id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at FROM tasks WHERE status NOT IN ('DONE','CANCELLED') AND due_at >= $1 AND due_at < $2 ORDER BY due_at ASC, priority DESC`
	return r.queryTasks(ctx, q, from, to)
}

func (r *taskRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	const q = `
		UPDATE tasks
		SET
			status       = $2::text::task_status,
			updated_at   = NOW(),
			completed_at = CASE WHEN $2::text = 'DONE' THEN NOW() ELSE completed_at END
		WHERE id = $1
		RETURNING id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at`

	t := &domain.Task{}
	err := r.db.QueryRow(ctx, q, id, string(status)).Scan(
		&t.ID, &t.Title, &t.Description, &t.Priority, &t.Status, &t.Source,
		&t.DueAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("task")
		}
		return nil, fmt.Errorf("taskRepo.UpdateStatus: %w", err)
	}
	return t, nil
}


func (r *taskRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error) {
	const q = `UPDATE tasks SET title = $2, description = $3, priority = $4, due_at = $5, updated_at = NOW() WHERE id = $1 RETURNING id, title, description, priority, status, source, due_at, completed_at, created_at, updated_at`

	t := &domain.Task{}
	err := r.db.QueryRow(ctx, q, id, input.Title, input.Description, input.Priority, input.DueAt).Scan(
		&t.ID, &t.Title, &t.Description, &t.Priority, &t.Status, &t.Source,
		&t.DueAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("task")
		}
		return nil, fmt.Errorf("taskRepo.Update: %w", err)
	}
	return t, nil
}

func (r *taskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM tasks WHERE id = $1`
	tag, err := r.db.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("taskRepo.Delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("task")
	}
	return nil
}

func (r *taskRepository) CountByStatus(ctx context.Context) ([]domain.StatusCount, error) {
	const q = `SELECT status, COUNT(*) FROM tasks GROUP BY status`
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("taskRepo.CountByStatus: %w", err)
	}
	defer rows.Close()

	var counts []domain.StatusCount
	for rows.Next() {
		var sc domain.StatusCount
		if err := rows.Scan(&sc.Status, &sc.Count); err != nil {
			return nil, err
		}
		counts = append(counts, sc)
	}
	return counts, rows.Err()
}

func (r *taskRepository) CountDoneThisWeek(ctx context.Context, from, to time.Time) (int64, error) {
	const q = `SELECT COUNT(*) FROM tasks WHERE status = 'DONE' AND completed_at >= $1 AND completed_at < $2`
	var count int64
	err := r.db.QueryRow(ctx, q, from, to).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("taskRepo.CountDoneThisWeek: %w", err)
	}
	return count, nil
}

// ─── helper ───────────────────────────────────────────────────────────────────

func (r *taskRepository) queryTasks(ctx context.Context, q string, args ...interface{}) ([]*domain.Task, error) {
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("taskRepo.query: %w", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		t := &domain.Task{}
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Priority, &t.Status, &t.Source,
			&t.DueAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// ─── MessageRepository ────────────────────────────────────────────────────────

type messageRepository struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

func NewMessageRepository(db *pgxpool.Pool, log *zap.Logger) domain.MessageRepository {
	return &messageRepository{db: db, log: log}
}

func (r *messageRepository) Create(ctx context.Context, msg *domain.Message) (*domain.Message, error) {
	const q = `INSERT INTO messages (message_id, chat_id, sender, text, type, raw_json) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, message_id, chat_id, sender, text, type, created_at, raw_json`

	rawJSON, _ := json.Marshal(msg.RawJSON)
	result := &domain.Message{}
	err := r.db.QueryRow(ctx, q, msg.MessageID, msg.ChatID, msg.Sender, msg.Text, msg.Type, rawJSON).Scan(
		&result.ID, &result.MessageID, &result.ChatID, &result.Sender, &result.Text,
		&result.Type, &result.CreatedAt, &result.RawJSON,
	)
	if err != nil {
		return nil, fmt.Errorf("messageRepo.Create: %w", err)
	}
	return result, nil
}

func (r *messageRepository) GetByMessageID(ctx context.Context, messageID string) (*domain.Message, error) {
	const q = `SELECT id, message_id, chat_id, sender, text, type, created_at, raw_json FROM messages WHERE message_id = $1`
	result := &domain.Message{}
	err := r.db.QueryRow(ctx, q, messageID).Scan(
		&result.ID, &result.MessageID, &result.ChatID, &result.Sender, &result.Text,
		&result.Type, &result.CreatedAt, &result.RawJSON,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("message")
		}
		return nil, fmt.Errorf("messageRepo.GetByMessageID: %w", err)
	}
	return result, nil
}

func (r *messageRepository) ListByChatID(ctx context.Context, chatID string, limit, offset int32) ([]*domain.Message, error) {
	const q = `SELECT id, message_id, chat_id, sender, text, type, created_at, raw_json FROM messages WHERE chat_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, q, chatID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("messageRepo.ListByChatID: %w", err)
	}
	defer rows.Close()

	var msgs []*domain.Message
	for rows.Next() {
		m := &domain.Message{}
		if err := rows.Scan(&m.ID, &m.MessageID, &m.ChatID, &m.Sender, &m.Text, &m.Type, &m.CreatedAt, &m.RawJSON); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

// ─── ReminderRepository ───────────────────────────────────────────────────────

type reminderRepository struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

func NewReminderRepository(db *pgxpool.Pool, log *zap.Logger) domain.ReminderRepository {
	return &reminderRepository{db: db, log: log}
}

func (r *reminderRepository) Create(ctx context.Context, taskID uuid.UUID, nextReminder *time.Time) (*domain.Reminder, error) {
	const q = `INSERT INTO reminders (task_id, next_reminder) VALUES ($1,$2) RETURNING id, task_id, next_reminder, last_reminder, reminder_count, is_active`
	rem := &domain.Reminder{}
	err := r.db.QueryRow(ctx, q, taskID, nextReminder).Scan(
		&rem.ID, &rem.TaskID, &rem.NextReminder, &rem.LastReminder, &rem.ReminderCount, &rem.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("reminderRepo.Create: %w", err)
	}
	return rem, nil
}

func (r *reminderRepository) GetByTaskID(ctx context.Context, taskID uuid.UUID) (*domain.Reminder, error) {
	const q = `SELECT id, task_id, next_reminder, last_reminder, reminder_count, is_active FROM reminders WHERE task_id = $1`
	rem := &domain.Reminder{}
	err := r.db.QueryRow(ctx, q, taskID).Scan(
		&rem.ID, &rem.TaskID, &rem.NextReminder, &rem.LastReminder, &rem.ReminderCount, &rem.IsActive,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("reminder")
		}
		return nil, fmt.Errorf("reminderRepo.GetByTaskID: %w", err)
	}
	return rem, nil
}

func (r *reminderRepository) ListDue(ctx context.Context, before time.Time) ([]*domain.DueReminder, error) {
	const q = `
		SELECT r.id, r.task_id, r.next_reminder, r.last_reminder, r.reminder_count, r.is_active,
		       t.title, t.priority, t.due_at, t.status
		FROM reminders r
		JOIN tasks t ON t.id = r.task_id
		WHERE r.is_active = TRUE
		  AND r.next_reminder <= $1
		  AND t.status NOT IN ('DONE', 'CANCELLED')`

	rows, err := r.db.Query(ctx, q, before)
	if err != nil {
		return nil, fmt.Errorf("reminderRepo.ListDue: %w", err)
	}
	defer rows.Close()

	var results []*domain.DueReminder
	for rows.Next() {
		dr := &domain.DueReminder{}
		if err := rows.Scan(
			&dr.ID, &dr.TaskID, &dr.NextReminder, &dr.LastReminder, &dr.ReminderCount, &dr.IsActive,
			&dr.TaskTitle, &dr.TaskPriority, &dr.TaskDueAt, &dr.TaskStatus,
		); err != nil {
			return nil, err
		}
		results = append(results, dr)
	}
	return results, rows.Err()
}

func (r *reminderRepository) Update(ctx context.Context, id uuid.UUID, nextReminder, lastReminder *time.Time) (*domain.Reminder, error) {
	const q = `UPDATE reminders SET next_reminder = $2, last_reminder = $3, reminder_count = reminder_count + 1 WHERE id = $1 RETURNING id, task_id, next_reminder, last_reminder, reminder_count, is_active`
	rem := &domain.Reminder{}
	err := r.db.QueryRow(ctx, q, id, nextReminder, lastReminder).Scan(
		&rem.ID, &rem.TaskID, &rem.NextReminder, &rem.LastReminder, &rem.ReminderCount, &rem.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("reminderRepo.Update: %w", err)
	}
	return rem, nil
}

func (r *reminderRepository) Deactivate(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE reminders SET is_active = FALSE WHERE id = $1`, id)
	return err
}

func (r *reminderRepository) DeactivateByTaskID(ctx context.Context, taskID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE reminders SET is_active = FALSE WHERE task_id = $1`, taskID)
	return err
}

// ─── ActivityLogRepository ────────────────────────────────────────────────────

type activityLogRepository struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

func NewActivityLogRepository(db *pgxpool.Pool, log *zap.Logger) domain.ActivityLogRepository {
	return &activityLogRepository{db: db, log: log}
}

func (r *activityLogRepository) Create(ctx context.Context, taskID *uuid.UUID, action string, metadata []byte) (*domain.ActivityLog, error) {
	const q = `INSERT INTO activity_logs (task_id, action, metadata) VALUES ($1,$2,$3) RETURNING id, task_id, action, metadata, created_at`
	al := &domain.ActivityLog{}
	err := r.db.QueryRow(ctx, q, taskID, action, metadata).Scan(
		&al.ID, &al.TaskID, &al.Action, &al.Metadata, &al.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("activityLogRepo.Create: %w", err)
	}
	return al, nil
}

func (r *activityLogRepository) ListByTaskID(ctx context.Context, taskID uuid.UUID) ([]*domain.ActivityLog, error) {
	const q = `SELECT id, task_id, action, metadata, created_at FROM activity_logs WHERE task_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, q, taskID)
	if err != nil {
		return nil, fmt.Errorf("activityLogRepo.ListByTaskID: %w", err)
	}
	defer rows.Close()

	var logs []*domain.ActivityLog
	for rows.Next() {
		al := &domain.ActivityLog{}
		if err := rows.Scan(&al.ID, &al.TaskID, &al.Action, &al.Metadata, &al.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, al)
	}
	return logs, rows.Err()
}
