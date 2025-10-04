-- Migration: Remove test data
-- Version: 000002
-- Description: Remove test users data

-- Удаление тестовых данных
DELETE FROM users WHERE username IN ('admin', 'user1');
