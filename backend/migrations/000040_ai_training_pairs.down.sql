ALTER TABLE ai_generation_sessions
    DROP COLUMN IF EXISTS finalized_at,
    DROP COLUMN IF EXISTS final_snapshot,
    DROP COLUMN IF EXISTS raw_output,
    DROP COLUMN IF EXISTS prompt_version;
