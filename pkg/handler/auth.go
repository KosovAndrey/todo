package handler

import (
	"errors"
	"fmt"
	"github.com/KosovAndrey/todo"
	"net/http"

	"github.com/KosovAndrey/todo/pkg/service"

	"github.com/gin-gonic/gin"
)

// @Summary SignUp
// @Tags auth
// @Description create new user account
// @ID create-account
// @Accept  json
// @Produce  json
// @Param input body todo.User true "user registration data"
// @Success 200 {object} map[string]interface{} "User ID"
// @Failure 400 {object} errorResponse "Invalid input data"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/auth/sign-up [post]
func (h *Handler) signUp(c *gin.Context) {
	const op = "handler.auth.signUp"

	var input todo.User

	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid input body")
		return
	}

	id, err := h.services.Authorization.CreateUser(input)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

type signInInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// @Summary SignIn
// @Tags auth
// @Description user login and get access token
// @ID login
// @Accept  json
// @Produce  json
// @Param input body signInInput true "user credentials"
// @Success 200 {object} map[string]interface{} "Access token"
// @Failure 400 {object} errorResponse "Invalid input data"
// @Failure 401 {object} errorResponse "Invalid credentials"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/auth/sign-in [post]
func (h *Handler) signIn(c *gin.Context) {
	const op = "handler.auth.signIn"

	var input signInInput

	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	token, err := h.services.Authorization.GenerateToken(input.Username, input.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			newErrorResponse(c, http.StatusUnauthorized, fmt.Errorf("%s: %w", op, err).Error())
			return
		}
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
