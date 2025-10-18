-- Таблица для отслеживания зависимостей между таблицами
CREATE TABLE IF NOT EXISTS table_dependencies (
                                                  id SERIAL PRIMARY KEY,
                                                  source_table VARCHAR(255) NOT NULL,
    source_field VARCHAR(255) NOT NULL,
    target_table VARCHAR(255) NOT NULL,
    target_field VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(source_table, source_field, target_table, target_field)
    );

-- Функция для автоматического обновления updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
RETURN NEW;
END;
$$ language 'plpgsql';

-- Триггер для excel_files
CREATE TRIGGER update_excel_files_updated_at BEFORE UPDATE ON excel_files
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Индексы для версионной системы
CREATE INDEX IF NOT EXISTS idx_table_dependencies_source ON table_dependencies(source_table, source_field);
CREATE INDEX IF NOT EXISTS idx_table_dependencies_target ON table_dependencies(target_table, target_field);