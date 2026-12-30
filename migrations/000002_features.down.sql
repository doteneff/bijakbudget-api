-- Destructive: drops budgets, assets, families and 2FA data.
-- Column type changes (NUMERIC(18,2), DATE) are intentionally not reverted.
BEGIN;
DROP TABLE IF EXISTS email_otps, assets, budgets;
ALTER TABLE transactions DROP COLUMN IF EXISTS family_id;
ALTER TABLE categories DROP COLUMN IF EXISTS user_id, DROP COLUMN IF EXISTS family_id;
ALTER TABLE users
    DROP COLUMN IF EXISTS family_id, DROP COLUMN IF EXISTS username, DROP COLUMN IF EXISTS phone,
    DROP COLUMN IF EXISTS avatar_url, DROP COLUMN IF EXISTS email_verified, DROP COLUMN IF EXISTS totp_secret,
    DROP COLUMN IF EXISTS totp_enabled, DROP COLUMN IF EXISTS totp_last_step, DROP COLUMN IF EXISTS recovery_codes,
    DROP COLUMN IF EXISTS failed_attempts, DROP COLUMN IF EXISTS locked_until, DROP COLUMN IF EXISTS token_version;
DROP TABLE IF EXISTS families;
COMMIT;
