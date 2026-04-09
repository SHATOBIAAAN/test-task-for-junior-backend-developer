-- Безопасность типов для серий задач
CREATE TYPE task_series_type AS ENUM ('daily', 'monthly', 'specific_dates', 'even_odd');
CREATE TYPE parity_type AS ENUM ('even', 'odd');

CREATE TABLE task_series (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    
    type task_series_type NOT NULL,
    interval INT,                
    month_days INT[],            
    dates DATE[],                
    parity parity_type,                 
    
    start_date DATE NOT NULL,
    end_date DATE,               
    last_generated_date DATE, 
    is_active BOOLEAN NOT NULL DEFAULT TRUE, 
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CHECK (end_date IS NULL OR end_date >= start_date),
    
    -- Валидация зависимости полей от типа
    CHECK (
        (type = 'daily' AND interval IS NOT NULL) OR 
        (type = 'monthly' AND month_days IS NOT NULL) OR 
        (type = 'specific_dates' AND dates IS NOT NULL) OR 
        (type = 'even_odd' AND parity IS NOT NULL)
    )
);

-- Изменение существующей таблицы tasks
ALTER TABLE tasks ADD COLUMN target_date DATE;
ALTER TABLE tasks ADD COLUMN series_id BIGINT REFERENCES task_series(id) ON DELETE CASCADE;

-- Ставим target_date равным created_at для существующих задач, чтобы не сломать консистентность
UPDATE tasks SET target_date = created_at::date WHERE target_date IS NULL;

-- Идемпотентность: не больше одной задачи из серии на один день
CREATE UNIQUE INDEX uniq_task_series_date ON tasks(series_id, target_date);

-- Индексы для скорости выборки
CREATE INDEX idx_tasks_target_date ON tasks(target_date);
CREATE INDEX idx_tasks_series_id ON tasks(series_id);
CREATE INDEX idx_tasks_status_target_date ON tasks(status, target_date);
