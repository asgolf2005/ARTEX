-- Dedupe verified outcomes by fingerprint, not by payload text. The existing
-- dedupe_key (cue+action) stays as the fallback for an empty fingerprint, so
-- two findings on one endpoint land on one lesson instead of two.
ALTER TABLE rsi_lessons ADD COLUMN IF NOT EXISTS fingerprint TEXT NOT NULL DEFAULT '';
ALTER TABLE rsi_lessons ADD COLUMN IF NOT EXISTS source_verified BOOLEAN NOT NULL DEFAULT false;
CREATE UNIQUE INDEX IF NOT EXISTS rsi_lessons_fingerprint_key
  ON rsi_lessons(kind, COALESCE(category_id,0), COALESCE(company_id,0), fingerprint)
  WHERE fingerprint <> '';
