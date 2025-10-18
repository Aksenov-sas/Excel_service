-- Таблица для хранения информации о загруженных файлах
CREATE TABLE IF NOT EXISTS excel_files (
id SERIAL PRIMARY KEY,
filename VARCHAR(255) NOT NULL,
original_name VARCHAR(255) NOT NULL,
table_name VARCHAR(255) UNIQUE NOT NULL,
sheet_name VARCHAR(255) NOT NULL,
row_count INTEGER NOT NULL,
column_count INTEGER NOT NULL,
columns JSONB NOT NULL,
status VARCHAR(50) NOT NULL DEFAULT 'processing',
created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица для хранения версионных коммитов
CREATE TABLE IF NOT EXISTS version_commits (
id VARCHAR(40) PRIMARY KEY,
message TEXT NOT NULL,
author VARCHAR(255) NOT NULL,
timestamp TIMESTAMP NOT NULL,
parent_hash VARCHAR(40),
changes JSONB NOT NULL,
table_deps JSONB,
FOREIGN KEY (parent_hash) REFERENCES version_commits(id)
);

-- Индексы для улучшения производительности
CREATE INDEX IF NOT EXISTS idx_excel_files_table_name ON excel_files(table_name);
CREATE INDEX IF NOT EXISTS idx_excel_files_created_at ON excel_files(created_at);
CREATE INDEX IF NOT EXISTS idx_version_commits_timestamp ON version_commits(timestamp);
CREATE INDEX IF NOT EXISTS idx_version_commits_author ON version_commits(author);
