ALTER TABLE camera_ingester_media ADD COLUMN status TEXT NOT NULL DEFAULT 'failed';
ALTER TABLE camera_ingester_media ADD COLUMN reason TEXT NOT NULL DEFAULT '';
