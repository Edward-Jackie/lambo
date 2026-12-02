CREATE TABLE IF NOT EXISTS system_job (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    task VARCHAR(32) NOT NULL,
    schedule VARCHAR(96) NOT NULL,
    enabled BOOLEAN NOT NULL,
    next_run BIGINT NOT NULL,
    created_at DATETIME(3),
    updated_at DATETIME(3),
    INDEX idx_job_due (enabled, next_run)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS system_job_run (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    job_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(64) NOT NULL,
    task VARCHAR(32) NOT NULL,
    source VARCHAR(12) NOT NULL,
    actor_id BIGINT UNSIGNED NOT NULL,
    started_at BIGINT NOT NULL,
    finished_at BIGINT NOT NULL,
    success BOOLEAN NOT NULL,
    message VARCHAR(256) NOT NULL,
    INDEX idx_job_run_history (job_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
