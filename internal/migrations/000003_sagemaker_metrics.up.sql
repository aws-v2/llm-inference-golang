ALTER TABLE pipeline_jobs
    ADD COLUMN IF NOT EXISTS instance_class VARCHAR(100) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS vcpus INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS mem_mib INTEGER NOT NULL DEFAULT 0;

ALTER TABLE llm_training_jobs
    ADD COLUMN IF NOT EXISTS max_runtime_seconds BIGINT,
    ADD COLUMN IF NOT EXISTS memory_limit_mib BIGINT;

CREATE TABLE IF NOT EXISTS sagemaker_usage_outbox (
    event_id VARCHAR(512) PRIMARY KEY,
    subject VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    delivered BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    delivered_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_sagemaker_usage_outbox_pending
    ON sagemaker_usage_outbox(delivered, created_at);
