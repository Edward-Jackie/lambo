-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM pragma_table_info('category') WHERE name = 'created_by')
ALTER TABLE category ADD COLUMN created_by INTEGER;

-- lambo:when SELECT NOT EXISTS (SELECT 1 FROM pragma_table_info('category') WHERE name = 'dept_id')
ALTER TABLE category ADD COLUMN dept_id INTEGER;

-- lambo:when SELECT 1
CREATE INDEX IF NOT EXISTS idx_category_created_by ON category (created_by);
CREATE INDEX IF NOT EXISTS idx_category_dept_id ON category (dept_id);
