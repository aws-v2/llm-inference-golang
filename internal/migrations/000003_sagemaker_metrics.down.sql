DROP TABLE IF EXISTS sagemaker_usage_outbox;
ALTER TABLE pipeline_jobs DROP COLUMN IF EXISTS mem_mib;
ALTER TABLE pipeline_jobs DROP COLUMN IF EXISTS vcpus;
ALTER TABLE pipeline_jobs DROP COLUMN IF EXISTS instance_class;
ALTER TABLE llm_training_jobs DROP COLUMN IF EXISTS memory_limit_mib;
ALTER TABLE llm_training_jobs DROP COLUMN IF EXISTS max_runtime_seconds;
