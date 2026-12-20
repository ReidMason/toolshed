CREATE TABLE culling_photos (
    path               TEXT PRIMARY KEY,
    companion          TEXT NOT NULL DEFAULT '',
    size               BIGINT NOT NULL,
    mod_time           TIMESTAMPTZ NOT NULL,
    companion_mod_time TIMESTAMPTZ,
    companion_size     BIGINT NOT NULL DEFAULT 0,
    captured_at        TIMESTAMPTZ,
    picks              TEXT[] NOT NULL DEFAULT '{}',
    picked             BOOLEAN NOT NULL DEFAULT FALSE,
    reviewed           BOOLEAN NOT NULL DEFAULT FALSE
);
