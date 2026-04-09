-- Удаление индексов
DROP INDEX IF EXISTS idx_tasks_status_target_date;
DROP INDEX IF EXISTS idx_tasks_series_id;
DROP INDEX IF EXISTS idx_tasks_target_date;
DROP INDEX IF EXISTS uniq_task_series_date;

-- Откат колонок в tasks
ALTER TABLE tasks DROP COLUMN IF EXISTS series_id;
ALTER TABLE tasks DROP COLUMN IF EXISTS target_date;

-- Удаление таблицы task_series
DROP TABLE IF EXISTS task_series;

-- Удаление типов (ENUM)
DROP TYPE IF EXISTS task_series_type;
DROP TYPE IF EXISTS parity_type;
