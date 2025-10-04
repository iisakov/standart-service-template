package migration

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

// MigrationConfig содержит конфигурацию для миграций
type MigrationConfig struct {
	DatabaseURL    string
	MigrationsPath string
}

// NewMigrationConfig создает новую конфигурацию миграций
func NewMigrationConfig(dbHost, dbPort, dbUser, dbPassword, dbName string) *MigrationConfig {
	databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	// Получаем абсолютный путь к папке с миграциями
	wd, _ := os.Getwd()
	migrationsPath := filepath.Join(wd, "migrations")

	return &MigrationConfig{
		DatabaseURL:    databaseURL,
		MigrationsPath: migrationsPath,
	}
}

// RunMigrations выполняет миграции
func (mc *MigrationConfig) RunMigrations() error {
	// Открываем соединение с базой данных
	db, err := sql.Open("postgres", mc.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Создаем драйвер для postgres
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create postgres driver: %w", err)
	}

	// Создаем экземпляр migrate
	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", mc.MigrationsPath),
		"postgres", driver)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Выполняем миграции
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Migrations completed successfully")
	return nil
}

// RollbackMigrations откатывает миграции
func (mc *MigrationConfig) RollbackMigrations() error {
	// Открываем соединение с базой данных
	db, err := sql.Open("postgres", mc.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Создаем драйвер для postgres
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create postgres driver: %w", err)
	}

	// Создаем экземпляр migrate
	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", mc.MigrationsPath),
		"postgres", driver)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Откатываем миграции
	if err := m.Down(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to rollback migrations: %w", err)
	}

	log.Println("Migrations rollback completed successfully")
	return nil
}

// GetMigrationVersion возвращает текущую версию миграции
func (mc *MigrationConfig) GetMigrationVersion() (uint, bool, error) {
	// Открываем соединение с базой данных
	db, err := sql.Open("postgres", mc.DatabaseURL)
	if err != nil {
		return 0, false, fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Создаем драйвер для postgres
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return 0, false, fmt.Errorf("failed to create postgres driver: %w", err)
	}

	// Создаем экземпляр migrate
	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", mc.MigrationsPath),
		"postgres", driver)
	if err != nil {
		return 0, false, fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Получаем версию
	version, dirty, err := m.Version()
	if err != nil {
		return 0, false, fmt.Errorf("failed to get migration version: %w", err)
	}

	return version, dirty, nil
}
