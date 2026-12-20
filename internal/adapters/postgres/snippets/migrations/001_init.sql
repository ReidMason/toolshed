CREATE TABLE snippets_snippets (
    seq        BIGINT GENERATED ALWAYS AS IDENTITY,
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    content    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX snippets_snippets_newest_first ON snippets_snippets (created_at DESC, seq DESC);
