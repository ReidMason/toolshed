ALTER TABLE camera_ingester_imports ADD COLUMN name TEXT NOT NULL DEFAULT '';
UPDATE camera_ingester_imports SET name = regexp_replace(directory, '^.*/', '');
