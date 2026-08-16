-- name: CreateChecklist :one
INSERT INTO checklists (
    title, day_of_week, execute_time, reminder_offset
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: GetChecklist :one
SELECT * FROM checklists
WHERE id = $1 LIMIT 1;

-- name: ListDueChecklists :many
SELECT * FROM checklists
WHERE is_active = true
  AND (day_of_week = $1 OR day_of_week = 'everyday')
  AND (last_reminded_date IS NULL OR last_reminded_date < CURRENT_DATE)
  AND CURRENT_TIME >= (execute_time - make_interval(mins := reminder_offset))
ORDER BY execute_time ASC;

-- name: MarkChecklistReminded :one
UPDATE checklists
SET last_reminded_date = CURRENT_DATE,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: CompleteChecklist :one
UPDATE checklists
SET last_completed_date = CURRENT_DATE,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeactivateChecklist :exec
UPDATE checklists
SET is_active = false,
    updated_at = NOW()
WHERE id = $1;
