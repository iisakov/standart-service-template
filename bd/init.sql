-- Создание базы данных balancer_bot

-- Создание таблицы пользователей
CREATE TABLE IF NOT EXISTS user (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Создание индексов для оптимизации запросов
CREATE INDEX IF NOT EXISTS idx_user_username ON user(username);
CREATE INDEX IF NOT EXISTS idx_user_email ON user(email);
CREATE INDEX IF NOT EXISTS idx_user_created_at ON user(created_at);

-- Вставка тестовых данных (опционально)
INSERT INTO user (username, email, password_hash) VALUES 
    ('admin', 'admin@example.com', '$2a$10$example_hash'),
    ('user1', 'user1@example.com', '$2a$10$example_hash')
ON CONFLICT (username) DO NOTHING;
