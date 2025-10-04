package config

import (
	"backend/api/health"
	"backend/api/user"
	"backend/internal/service"
	"backend/internal/storage"
	"backend/internal/storage/postgre"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func InitEngine() *gin.Engine {
	router := gin.Default()

	// Настройка CORS
	router.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Инициализация storage
	dbConfig := LoadDatabaseConfig()
	storageConfig := &postgre.DBConnect{
		HOST:     dbConfig.Host,
		PORT:     dbConfig.Port,
		USER:     dbConfig.User,
		PASSWORD: dbConfig.Password,
		DBNAME:   dbConfig.DBName,
	}

	var storageImpl storage.Storage = postgre.New(storageConfig)

	// Инициализация сервисов
	userService := service.NewUserService(storageImpl)

	// Инициализация handlers
	userHandler := user.NewUserHandler(userService)
	healthHandler := health.NewHealthHandler(nil) // Пока без БД для простоты

	// Настройка роутов
	// Health check endpoints
	router.GET("/health", healthHandler.HealthCheck)

	// API endpoints
	uRouter := router.Group("user/")
	uRouter.GET("/", userHandler.GetUsers)

	return router
}
