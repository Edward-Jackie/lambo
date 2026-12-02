CREATE TABLE IF NOT EXISTS system_job (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    task TEXT NOT NULL,
    schedule TEXT NOT NULL,
    enabled NUMERIC NOT NULL,
    next_run INTEGER NOT NULL,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_job_due ON system_job (enabled, next_run);

CREATE TABLE IF NOT EXISTS system_job_run (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    job_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    task TEXT NOT NULL,
    source TEXT NOT NULL,
    actor_id INTEGER NOT NULL,
    started_at INTEGER NOT NULL,
    finished_at INTEGER NOT NULL,
    success NUMERIC NOT NULL,
    message TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_job_run_history ON system_job_run (job_id, id);
