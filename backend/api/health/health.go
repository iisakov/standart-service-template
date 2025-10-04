package health

import (
	"backend/internal/model"
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthHandler обрабатывает запросы health check
type HealthHandler struct {
	db *sql.DB
}

// NewHealthHandler создает новый экземпляр HealthHandler
func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

// HealthCheck возвращает статус приложения
func (h *HealthHandler) HealthCheck(ctx *gin.Context) {
	// Проверяем подключение к базе данных
	dbStatus := true
	if h.db != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := h.db.PingContext(ctx); err != nil {
			dbStatus = false
		}
	}

	status := "Сервис запущен"
	httpStatus := http.StatusOK

	if !dbStatus {
		status = "база данных недоступна"
		httpStatus = http.StatusServiceUnavailable
	}

	ctx.JSON(httpStatus, model.NewResponse(status, "SERVICE_RUNNING", dbStatus))
}
