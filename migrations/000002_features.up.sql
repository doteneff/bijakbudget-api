BEGIN;

CREATE TABLE IF NOT EXISTS families (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    invite_code VARCHAR(16) UNIQUE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS family_id UUID REFERENCES families(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS username VARCHAR(30),
    ADD COLUMN IF NOT EXISTS phone VARCHAR(20),
    ADD COLUMN IF NOT EXISTS avatar_url VARCHAR(255),
    ADD COLUMN IF NOT EXISTS email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS totp_secret VARCHAR(64),
    ADD COLUMN IF NOT EXISTS totp_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS totp_last_step BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS recovery_codes TEXT,
    ADD COLUMN IF NOT EXISTS failed_attempts INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS token_version INT NOT NULL DEFAULT 0;
ALTER TABLE users ALTER COLUMN avatar_color SET DEFAULT 0;
UPDATE users SET email_verified = TRUE WHERE provider = 'google';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users (LOWER(username)) WHERE username IS NOT NULL;

-- A row belongs to the family book when family_id is set, otherwise to its creator's personal book.
ALTER TABLE categories
    ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS family_id UUID REFERENCES families(id) ON DELETE CASCADE;
ALTER TABLE categories ALTER COLUMN monthly_limit TYPE NUMERIC(18,2);

-- Give pre-existing categories an owner: first whoever used them, else the only user.
UPDATE categories c SET user_id = (
    SELECT t.member_id FROM transactions t WHERE t.category_id = c.id ORDER BY t.created_at LIMIT 1
) WHERE c.user_id IS NULL;
UPDATE categories SET user_id = (SELECT id FROM users LIMIT 1)
    WHERE user_id IS NULL AND (SELECT COUNT(*) FROM users) = 1;

ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS family_id UUID REFERENCES families(id) ON DELETE CASCADE;
ALTER TABLE transactions ALTER COLUMN amount TYPE NUMERIC(18,2);
ALTER TABLE transactions ALTER COLUMN date TYPE DATE USING (date AT TIME ZONE 'Asia/Jakarta')::date;
CREATE INDEX IF NOT EXISTS idx_transactions_personal ON transactions (member_id, date) WHERE family_id IS NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_family ON transactions (family_id, date) WHERE family_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS budgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_id UUID REFERENCES families(id) ON DELETE CASCADE,
    month CHAR(7) NOT NULL,
    amount NUMERIC(18,2) NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_budgets_personal ON budgets (user_id, month) WHERE family_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_budgets_family ON budgets (family_id, month) WHERE family_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_id UUID REFERENCES families(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL,
    value NUMERIC(18,2) NOT NULL,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_assets_owner ON assets (user_id, family_id);

CREATE TABLE IF NOT EXISTS email_otps (
    email VARCHAR(100) PRIMARY KEY,
    code_hash CHAR(64) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL,
    attempts INT NOT NULL DEFAULT 0
);

COMMIT;
