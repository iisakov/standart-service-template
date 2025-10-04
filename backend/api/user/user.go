package user

import (
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) GetUsers(ctx *gin.Context) {
	h.userService.GetUsers()
	ctx.JSON(200, gin.H{"message": "Users retrieved successfully"})
}
