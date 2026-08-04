-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enum types
CREATE TYPE task_status AS ENUM ('TODO', 'IN_PROGRESS', 'WAITING', 'DONE', 'CANCELLED');
CREATE TYPE task_priority AS ENUM ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL');
CREATE TYPE task_source AS ENUM ('WHATSAPP', 'AI', 'SYSTEM');
CREATE TYPE message_type AS ENUM ('text', 'image', 'video', 'audio', 'document', 'sticker', 'other');

-- messages
CREATE TABLE messages (
    id          UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    message_id  VARCHAR(255) NOT NULL UNIQUE,
    chat_id     VARCHAR(255) NOT NULL,
    sender      VARCHAR(255) NOT NULL,
    text        TEXT,
    type        message_type NOT NULL DEFAULT 'text',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    raw_json    JSONB
);

CREATE INDEX idx_messages_chat_id   ON messages (chat_id);
CREATE INDEX idx_messages_created_at ON messages (created_at);

-- tasks
CREATE TABLE tasks (
    id           UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    title        VARCHAR(500)  NOT NULL,
    description  TEXT,
    priority     task_priority NOT NULL DEFAULT 'MEDIUM',
    status       task_status   NOT NULL DEFAULT 'TODO',
    source       task_source   NOT NULL DEFAULT 'WHATSAPP',
    due_at       TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_status    ON tasks (status);
CREATE INDEX idx_tasks_due_at    ON tasks (due_at);
CREATE INDEX idx_tasks_priority  ON tasks (priority);
CREATE INDEX idx_tasks_created_at ON tasks (created_at);

-- reminders
CREATE TABLE reminders (
    id             UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    task_id        UUID        NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    next_reminder  TIMESTAMPTZ,
    last_reminder  TIMESTAMPTZ,
    reminder_count INT         NOT NULL DEFAULT 0,
    is_active      BOOLEAN     NOT NULL DEFAULT TRUE
);

CREATE INDEX idx_reminders_task_id       ON reminders (task_id);
CREATE INDEX idx_reminders_next_reminder ON reminders (next_reminder);
CREATE INDEX idx_reminders_is_active     ON reminders (is_active);

-- activity_logs
CREATE TABLE activity_logs (
    id         UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    task_id    UUID        REFERENCES tasks (id) ON DELETE SET NULL,
    action     VARCHAR(100) NOT NULL,
    metadata   JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_activity_logs_task_id    ON activity_logs (task_id);
CREATE INDEX idx_activity_logs_created_at ON activity_logs (created_at);
