package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	authorizationHeader = "Authorization"
	userCtx             = "userId"
)

func (h *Handler) userIdentity(c *gin.Context) {
	const op = "handler.middleware.userIdentity"

	header := c.GetHeader(authorizationHeader)
	if header == "" {
		newErrorResponse(c, http.StatusUnauthorized, "empty auth header")
		return
	}

	headerParts := strings.Split(header, " ")
	if len(headerParts) != 2 || headerParts[0] != "Bearer" {
		newErrorResponse(c, http.StatusUnauthorized, "invalid auth header")
		return
	}

	if len(headerParts[1]) == 0 {
		newErrorResponse(c, http.StatusUnauthorized, "token is empty")
		return
	}

	userId, err := h.services.Authorization.ParseToken(headerParts[1])
	if err != nil {
		newErrorResponse(c, http.StatusUnauthorized, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.Set(userCtx, userId)
}

func getUserId(c *gin.Context) (int, error) {
	const op = "handler.middleware.getUserId"

	id, ok := c.Get(userCtx)
	if !ok {
		return 0, fmt.Errorf("%s: %w", op, ErrUserIDNotFound)
	}

	idInt, ok := id.(int)
	if !ok {
		return 0, fmt.Errorf("%s: %w", op, ErrInvalidUserIDType)
	}

	return idInt, nil
}
