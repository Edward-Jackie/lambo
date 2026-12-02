CREATE TABLE IF NOT EXISTS system_job (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    task VARCHAR(32) NOT NULL,
    schedule VARCHAR(96) NOT NULL,
    enabled BOOLEAN NOT NULL,
    next_run BIGINT NOT NULL,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_job_due ON system_job (enabled, next_run);

CREATE TABLE IF NOT EXISTS system_job_run (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL,
    name VARCHAR(64) NOT NULL,
    task VARCHAR(32) NOT NULL,
    source VARCHAR(12) NOT NULL,
    actor_id BIGINT NOT NULL,
    started_at BIGINT NOT NULL,
    finished_at BIGINT NOT NULL,
    success BOOLEAN NOT NULL,
    message VARCHAR(256) NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_job_run_history ON system_job_run (job_id, id);
