CREATE TABLE checklists (
    id                 UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    title              VARCHAR(500) NOT NULL,
    day_of_week        VARCHAR(20)  NOT NULL, -- e.g., 'monday', 'everyday'
    execute_time       TIME         NOT NULL,
    reminder_offset    INT          NOT NULL, -- minutes before execute_time
    last_reminded_date DATE,                  -- to track if reminded today
    last_completed_date DATE,                 -- to track if done today
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_checklists_day_of_week ON checklists (day_of_week);
CREATE INDEX idx_checklists_is_active   ON checklists (is_active);
