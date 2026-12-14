-- Task provenance: who opened a task and under what authorisation. Rows that
-- predate the columns default to the literal 'pre-provenance' rather than NULL,
-- so no reader needs COALESCE.
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS created_by TEXT NOT NULL DEFAULT 'pre-provenance';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS authorisation_basis TEXT NOT NULL DEFAULT 'pre-provenance';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS authorisation_note TEXT;
UPDATE tasks SET created_by='pre-provenance' WHERE created_by IS NULL OR created_by='';
UPDATE tasks SET authorisation_basis='pre-provenance' WHERE authorisation_basis IS NULL OR authorisation_basis='';
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS tasks_authorisation_basis_check;
ALTER TABLE tasks ADD CONSTRAINT tasks_authorisation_basis_check CHECK (authorisation_basis IN ('internal-lab','owner-request','client-sow','ctf','pre-provenance'));
