package config

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	"backend/internal/migration"

	_ "github.com/lib/pq"
)

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

func LoadDatabaseConfig() *DatabaseConfig {
	port, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))

	return &DatabaseConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     port,
		User:     getEnv("DB_USER", "app"),
		Password: getEnv("DB_PASSWORD", "app"),
		DBName:   getEnv("DB_NAME", "app"),
	}
}

// ConnectToDatabase устанавливает соединение с базой данных
func (db *DatabaseConfig) ConnectToDatabase() (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		db.Host, db.Port, db.User, db.Password, db.DBName)

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Проверяем соединение
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return conn, nil
}

// RunMigrations выполняет миграции базы данных
func (db *DatabaseConfig) RunMigrations() error {
	migrationConfig := migration.NewMigrationConfig(
		db.Host,
		strconv.Itoa(db.Port),
		db.User,
		db.Password,
		db.DBName,
	)

	return migrationConfig.RunMigrations()
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
