package handler

import (
	"gin-app/internal/dto"
	"gin-app/internal/mapper"
	"gin-app/internal/repository"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserRepo *repository.UserRepository
}

func NewUserHandler(userRepo *repository.UserRepository) *UserHandler {
	return &UserHandler{UserRepo: userRepo}
}

func (h *UserHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "pong"})
}

func (h *UserHandler) GetUsersStatic(c *gin.Context) {
	users := []string{"Alice", "Bob"}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *UserHandler) CreateUserStatic(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "user created"})
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	ctx := c.Request.Context()

	users, err := h.UserRepo.FindAll(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	responses := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		responses = append(responses, mapper.ToUserReponse(u))
	}

	c.JSON(http.StatusOK, responses)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	log.Println("Create user handler hit")
	var req dto.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	user, err := h.UserRepo.CreateUser(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, user)
}
