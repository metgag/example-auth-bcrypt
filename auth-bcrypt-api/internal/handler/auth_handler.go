package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"example/auth-bcrypt-api/internal/dto"
	"example/auth-bcrypt-api/internal/storage"
	"example/auth-bcrypt-api/internal/utils"
)

func RegisterHandler(c *gin.Context) {
	var req dto.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("[ERR] registerHandler 1", err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid request body"))
		return
	}

	if _, exists := storage.GetUserByEmail(req.Email); exists {
		c.JSON(http.StatusConflict, dto.NewErrorResponse("Email already registered"))
		return
	}

	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		log.Println("[ERR] registerHandler 2", err)
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse("Server error to hash password"))
		return
	}

	storage.SaveUser(req.Email, hashed)
	c.JSON(http.StatusCreated, dto.NewSuccessResponse(
		"User created successfully", dto.AuthResponse{Email: req.Email},
	))
}

func LoginHandler(c *gin.Context) {
	var req dto.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("[ERR] loginHandler 1", err)
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid request body"))
		return
	}

	user, exists := storage.GetUserByEmail(req.Email)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.NewErrorResponse("Invalid email or password"))
		return
	}

	if !utils.ComparePassword(user.Password, req.Password) {
		c.JSON(http.StatusUnauthorized, dto.NewErrorResponse("Invalid email or password"))
		return
	}

	c.JSON(http.StatusOK, dto.NewSuccessResponse(
		"Login successfully", dto.AuthResponse{Email: req.Email},
	))
}
