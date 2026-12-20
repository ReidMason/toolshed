CREATE TABLE files_bundles (
    seq        BIGINT GENERATED ALWAYS AS IDENTITY,
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX files_bundles_newest_first ON files_bundles (created_at DESC, seq DESC);

CREATE TABLE files_bundle_files (
    bundle_id TEXT NOT NULL REFERENCES files_bundles (id) ON DELETE CASCADE,
    position  INTEGER NOT NULL,
    path      TEXT NOT NULL,
    size      BIGINT NOT NULL,
    key       TEXT NOT NULL,
    PRIMARY KEY (bundle_id, position),
    UNIQUE (bundle_id, path)
);
