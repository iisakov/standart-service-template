-- Migration: Insert test data
-- Version: 000002
-- Description: Insert test users data

-- Вставка тестовых данных
INSERT INTO users (username, email, password_hash) VALUES 
    ('admin', 'admin@example.com', '$2a$10$example_hash'),
    ('user1', 'user1@example.com', '$2a$10$example_hash')
ON CONFLICT (username) DO NOTHING;
