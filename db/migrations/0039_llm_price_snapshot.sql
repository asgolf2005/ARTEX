-- A profile name must resolve to one price row: the usage roll-up joins by name.
-- Existing duplicates make this fail loudly (report the count, do not dedupe).
CREATE UNIQUE INDEX IF NOT EXISTS llm_profiles_name_key ON llm_profiles(name);

-- Snapshot the price on each usage row at write time, so editing a profile price
-- later cannot retroactively re-price history. NULL on rows written before this
-- migration (and on env-only profiles) falls back to the live join.
ALTER TABLE llm_usage ADD COLUMN IF NOT EXISTS price_input_per_m  NUMERIC;
ALTER TABLE llm_usage ADD COLUMN IF NOT EXISTS price_output_per_m NUMERIC;
