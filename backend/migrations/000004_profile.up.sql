CREATE TABLE IF NOT EXISTS system_account_profile (
 account_id BIGINT PRIMARY KEY NOT NULL,
 email VARCHAR(254) NOT NULL,
 introduction VARCHAR(500) NOT NULL,
 avatar TEXT NOT NULL
);
