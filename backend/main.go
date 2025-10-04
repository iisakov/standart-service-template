package main

import (
	"backend/config"
	"log"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/swag/example/basic/docs"
)

func main() {
	// Загружаем конфигурацию базы данных
	dbConfig := config.LoadDatabaseConfig()

	// Выполняем миграции
	log.Println("Running database migrations...")
	if err := dbConfig.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Database migrations completed successfully")

	// Инициализируем роутер
	docs.SwaggerInfo.Host = "localhost:8080"
	router := config.InitEngine()

	router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	log.Println("Starting server on :8080")
	err := router.Run(":8080")
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
