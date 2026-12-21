CREATE TABLE camera_ingester_cameras (
    seq       BIGINT GENERATED ALWAYS AS IDENTITY,
    id        TEXT PRIMARY KEY,
    name      TEXT NOT NULL,
    directory TEXT NOT NULL UNIQUE,
    serials   TEXT[] NOT NULL DEFAULT '{}',
    layouts   TEXT[] NOT NULL DEFAULT '{}'
);

ALTER TABLE camera_ingester_imports
    ADD COLUMN camera_id TEXT REFERENCES camera_ingester_cameras (id) ON DELETE SET NULL;
