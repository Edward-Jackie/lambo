-- 旧分类的真实归属未知，保留空值；有权查看全部数据的人员仍可维护。
ALTER TABLE category ADD COLUMN IF NOT EXISTS created_by BIGINT, ADD COLUMN IF NOT EXISTS dept_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_category_created_by ON category (created_by);
CREATE INDEX IF NOT EXISTS idx_category_dept_id ON category (dept_id);
