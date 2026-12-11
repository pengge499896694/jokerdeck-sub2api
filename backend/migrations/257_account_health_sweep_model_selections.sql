-- Persist the model selected for each account after model discovery.
ALTER TABLE account_health_sweeps
    ADD COLUMN IF NOT EXISTS account_model_ids JSONB NOT NULL DEFAULT '{}'::jsonb;
