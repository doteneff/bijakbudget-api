BEGIN;
-- The cash, bank account or e-wallet a transaction was paid from or received in.
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS asset_id UUID REFERENCES assets(id) ON DELETE SET NULL;

CREATE TABLE IF NOT EXISTS bills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_id UUID REFERENCES families(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    amount NUMERIC(18,2) NOT NULL,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    asset_id UUID REFERENCES assets(id) ON DELETE SET NULL,
    frequency VARCHAR(10) NOT NULL,
    next_due DATE NOT NULL,
    due_day INT NOT NULL, -- keeps a bill due on the 31st from drifting to the 28th after February
    payments_left INT, -- for installments; null repeats forever
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_bills_personal ON bills (user_id, next_due) WHERE family_id IS NULL;
CREATE INDEX IF NOT EXISTS idx_bills_family ON bills (family_id, next_due) WHERE family_id IS NOT NULL;
COMMIT;
