BEGIN;
-- Storage key of the attached receipt photo.
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS receipt TEXT;
COMMIT;
