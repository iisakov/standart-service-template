-- Migration: Drop users table
-- Version: 000001
-- Description: Drop users table and related objects

-- Удаление триггера
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

-- Удаление функции
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Удаление индексов
DROP INDEX IF EXISTS idx_users_created_at;
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_username;

-- Удаление таблицы
DROP TABLE IF EXISTS users;
