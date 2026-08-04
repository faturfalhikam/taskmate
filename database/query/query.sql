-- name: CreateMessage :one
INSERT INTO messages (message_id, chat_id, sender, text, type, raw_json)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetMessageByMessageID :one
SELECT * FROM messages WHERE message_id = $1;

-- name: ListMessagesByChatID :many
SELECT * FROM messages
WHERE chat_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateTask :one
INSERT INTO tasks (title, description, priority, status, source, due_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetTaskByID :one
SELECT * FROM tasks WHERE id = $1;

-- name: ListTasks :many
SELECT * FROM tasks
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListTasksByStatus :many
SELECT * FROM tasks
WHERE status = $1
ORDER BY due_at ASC NULLS LAST, priority DESC;

-- name: ListTasksDueToday :many
SELECT * FROM tasks
WHERE status NOT IN ('DONE', 'CANCELLED')
  AND due_at >= $1
  AND due_at < $2
ORDER BY due_at ASC, priority DESC;

-- name: ListOverdueTasks :many
SELECT * FROM tasks
WHERE status NOT IN ('DONE', 'CANCELLED')
  AND due_at < $1
ORDER BY due_at ASC, priority DESC;

-- name: ListTasksDueThisWeek :many
SELECT * FROM tasks
WHERE status NOT IN ('DONE', 'CANCELLED')
  AND due_at >= $1
  AND due_at < $2
ORDER BY due_at ASC, priority DESC;

-- name: UpdateTaskStatus :one
UPDATE tasks
SET status = $2, updated_at = NOW(), completed_at = CASE WHEN $2::task_status = 'DONE' THEN NOW() ELSE completed_at END
WHERE id = $1
RETURNING *;

-- name: UpdateTask :one
UPDATE tasks
SET title = $2, description = $3, priority = $4, due_at = $5, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteTask :exec
DELETE FROM tasks WHERE id = $1;

-- name: CountTasksByStatus :many
SELECT status, COUNT(*) as count
FROM tasks
GROUP BY status;

-- name: CountTasksDoneThisWeek :one
SELECT COUNT(*) FROM tasks
WHERE status = 'DONE'
  AND completed_at >= $1
  AND completed_at < $2;

-- name: CreateReminder :one
INSERT INTO reminders (task_id, next_reminder)
VALUES ($1, $2)
RETURNING *;

-- name: GetReminderByTaskID :one
SELECT * FROM reminders WHERE task_id = $1;

-- name: ListDueReminders :many
SELECT r.*, t.title, t.priority, t.due_at, t.status
FROM reminders r
JOIN tasks t ON t.id = r.task_id
WHERE r.is_active = TRUE
  AND r.next_reminder <= $1
  AND t.status NOT IN ('DONE', 'CANCELLED');

-- name: UpdateReminder :one
UPDATE reminders
SET next_reminder = $2, last_reminder = $3, reminder_count = reminder_count + 1
WHERE id = $1
RETURNING *;

-- name: DeactivateReminder :exec
UPDATE reminders SET is_active = FALSE WHERE id = $1;

-- name: DeactivateReminderByTaskID :exec
UPDATE reminders SET is_active = FALSE WHERE task_id = $1;

-- name: CreateActivityLog :one
INSERT INTO activity_logs (task_id, action, metadata)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListActivityLogsByTaskID :many
SELECT * FROM activity_logs
WHERE task_id = $1
ORDER BY created_at DESC;
