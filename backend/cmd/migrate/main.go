package main

import (
	"backend/internal/migration"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	var (
		command = flag.String("command", "up", "Migration command: up, down, version")
		host    = flag.String("host", "localhost", "Database host")
		port    = flag.String("port", "5432", "Database port")
		user    = flag.String("user", "postgres", "Database user")
		pass    = flag.String("pass", "password", "Database password")
		dbname  = flag.String("db", "balancer_bot", "Database name")
	)
	flag.Parse()

	// Создаем конфигурацию миграций
	migrationConfig := migration.NewMigrationConfig(*host, *port, *user, *pass, *dbname)

	switch *command {
	case "up":
		fmt.Println("Running migrations...")
		if err := migrationConfig.RunMigrations(); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		fmt.Println("Migrations completed successfully")

	case "down":
		fmt.Println("Rolling back migrations...")
		if err := migrationConfig.RollbackMigrations(); err != nil {
			log.Fatalf("Rollback failed: %v", err)
		}
		fmt.Println("Migrations rollback completed successfully")

	case "version":
		version, dirty, err := migrationConfig.GetMigrationVersion()
		if err != nil {
			log.Fatalf("Failed to get migration version: %v", err)
		}
		fmt.Printf("Current migration version: %d (dirty: %t)\n", version, dirty)

	default:
		fmt.Printf("Unknown command: %s\n", *command)
		fmt.Println("Available commands: up, down, version")
		os.Exit(1)
	}
}
