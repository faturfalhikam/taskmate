-- snippets: store credentials and notes from WhatsApp
CREATE TYPE snippet_category AS ENUM ('credential', 'note');

CREATE TABLE snippets (
    id         UUID             PRIMARY KEY DEFAULT uuid_generate_v4(),
    category   snippet_category NOT NULL,
    title      VARCHAR(500)     NOT NULL,
    content    TEXT             NOT NULL,
    created_at TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_snippets_category   ON snippets (category);
CREATE INDEX idx_snippets_created_at ON snippets (created_at);
-- Full-text search index
CREATE INDEX idx_snippets_title_gin  ON snippets USING gin(to_tsvector('simple', title));
CREATE INDEX idx_snippets_content_gin ON snippets USING gin(to_tsvector('simple', content));
