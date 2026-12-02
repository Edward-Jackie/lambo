-- 撤销归属字段前，需先移除引用这些字段的索引。
DROP INDEX IF EXISTS idx_category_created_by;
DROP INDEX IF EXISTS idx_category_dept_id;
ALTER TABLE category DROP COLUMN dept_id;
ALTER TABLE category DROP COLUMN created_by;
