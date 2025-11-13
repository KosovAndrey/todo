package handler

import (
	"errors"
	"fmt"
	"github.com/KosovAndrey/todo"
	"net/http"
	"strconv"

	"github.com/KosovAndrey/todo/pkg/service"

	"github.com/gin-gonic/gin"
)

// @Summary Create todo list
// @Security ApiKeyAuth
// @Tags lists
// @Description create a new todo list
// @ID create-list
// @Accept  json
// @Produce  json
// @Param input body todo.TodoList true "todo list data"
// @Success 200 {object} map[string]interface{} "Created list ID"
// @Failure 400 {object} errorResponse "Invalid input data"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/lists [post]
func (h *Handler) createList(c *gin.Context) {
	const op = "handler.list.createList"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	var input todo.TodoList
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	id, err := h.services.TodoList.Create(userId, input)
	if err != nil || id <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

type getAllListsResponse struct {
	Data []todo.TodoList `json:"data"`
}

// @Summary Get All Lists
// @Security ApiKeyAuth
// @Tags lists
// @Description get all todo lists for authenticated user
// @ID get-all-lists
// @Accept  json
// @Produce  json
// @Success 200 {object} getAllListsResponse "List of todo lists"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/lists [get]
func (h *Handler) getAllLists(c *gin.Context) {
	const op = "handler.list.getAllLists"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	lists, err := h.services.TodoList.GetAll(userId)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, getAllListsResponse{
		Data: lists,
	})
}

// @Summary Get List By Id
// @Security ApiKeyAuth
// @Tags lists
// @Description get todo list by ID
// @ID get-list-by-id
// @Accept  json
// @Produce  json
// @Param id path int true "List ID"
// @Success 200 {object} todo.TodoList "Todo list"
// @Failure 400 {object} errorResponse "Invalid ID parameter"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 404 {object} errorResponse "List not found"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/lists/{id} [get]
func (h *Handler) getListById(c *gin.Context) {
	const op = "handler.list.getListById"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	list, err := h.services.TodoList.GetById(userId, id)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			newErrorResponse(c, http.StatusNotFound, fmt.Errorf("%s: %w", op, err).Error())
			return
		}
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, list)
}

// @Summary Update List
// @Security ApiKeyAuth
// @Tags lists
// @Description update todo list by ID
// @ID update-list
// @Accept  json
// @Produce  json
// @Param id path int true "List ID"
// @Param input body todo.UpdateListInput true "update data"
// @Success 200 {object} statusResponse "Success"
// @Failure 400 {object} errorResponse "Invalid input data"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 404 {object} errorResponse "List not found"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/lists/{id} [put]
func (h *Handler) updateList(c *gin.Context) {
	const op = "handler.list.updateList"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	var input todo.UpdateListInput
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	if err := h.services.TodoList.Update(userId, id, input); err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			newErrorResponse(c, http.StatusNotFound, fmt.Errorf("%s: %w", op, err).Error())
			return
		}
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, statusResponse{"ok"})
}

// @Summary Delete List
// @Security ApiKeyAuth
// @Tags lists
// @Description delete todo list by ID
// @ID delete-list
// @Accept  json
// @Produce  json
// @Param id path int true "List ID"
// @Success 200 {object} statusResponse "Success"
// @Failure 400 {object} errorResponse "Invalid ID parameter"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 404 {object} errorResponse "List not found"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/lists/{id} [delete]
func (h *Handler) deleteList(c *gin.Context) {
	const op = "handler.list.deleteList"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	err = h.services.TodoList.Delete(userId, id)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			newErrorResponse(c, http.StatusNotFound, fmt.Errorf("%s: %w", op, err).Error())
			return
		}
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, statusResponse{
		Status: "ok",
	})
}
