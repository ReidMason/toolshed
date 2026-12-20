ALTER TABLE camera_ingester_media ADD COLUMN modified_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE camera_ingester_media ADD COLUMN hash TEXT NOT NULL DEFAULT '';

CREATE INDEX camera_ingester_media_stored_lookup ON camera_ingester_media (path, size, modified_at);

CREATE TABLE camera_ingester_skipped (
    import_id TEXT NOT NULL REFERENCES camera_ingester_imports (id) ON DELETE CASCADE,
    path      TEXT NOT NULL,
    size      BIGINT NOT NULL,
    PRIMARY KEY (import_id, path)
);
