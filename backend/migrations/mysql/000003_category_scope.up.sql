-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'category' AND column_name = 'created_by')
ALTER TABLE category ADD COLUMN created_by BIGINT UNSIGNED;

-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'category' AND column_name = 'dept_id')
ALTER TABLE category ADD COLUMN dept_id BIGINT UNSIGNED;

-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'category' AND index_name = 'idx_category_created_by')
CREATE INDEX idx_category_created_by ON category (created_by);

-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'category' AND index_name = 'idx_category_dept_id')
CREATE INDEX idx_category_dept_id ON category (dept_id);
