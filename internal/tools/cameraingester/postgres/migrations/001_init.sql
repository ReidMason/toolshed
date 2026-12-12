CREATE TABLE camera_ingester_imports (
    seq        BIGINT GENERATED ALWAYS AS IDENTITY,
    id         TEXT PRIMARY KEY,
    directory  TEXT NOT NULL,
    status     TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX camera_ingester_imports_newest_first ON camera_ingester_imports (created_at DESC, seq DESC);

CREATE TABLE camera_ingester_media (
    import_id TEXT NOT NULL REFERENCES camera_ingester_imports (id) ON DELETE CASCADE,
    path      TEXT NOT NULL,
    type      TEXT NOT NULL,
    size      BIGINT NOT NULL,
    PRIMARY KEY (import_id, path)
);

CREATE TABLE camera_ingester_ignored (
    import_id TEXT NOT NULL REFERENCES camera_ingester_imports (id) ON DELETE CASCADE,
    path      TEXT NOT NULL,
    reason    TEXT NOT NULL,
    PRIMARY KEY (import_id, path)
);
