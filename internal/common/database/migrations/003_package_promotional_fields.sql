-- Merge promotional packages into packages table
DROP TABLE IF EXISTS promotional_packages;

ALTER TABLE packages
    ADD COLUMN IF NOT EXISTS is_promotional BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ;

ALTER TABLE packages DROP CONSTRAINT IF EXISTS packages_promotional_expires_check;
ALTER TABLE packages ADD CONSTRAINT packages_promotional_expires_check
    CHECK (NOT is_promotional OR expires_at IS NOT NULL);

CREATE INDEX IF NOT EXISTS idx_packages_is_promotional ON packages(is_promotional);
CREATE INDEX IF NOT EXISTS idx_packages_expires_at ON packages(expires_at);
