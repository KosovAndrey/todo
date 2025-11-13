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

// @Summary Create Item
// @Security ApiKeyAuth
// @Tags items
// @Description create new todo item in a list
// @ID create-item
// @Accept  json
// @Produce  json
// @Param id path int true "List ID"
// @Param input body todo.TodoItem true "todo item data"
// @Success 200 {object} map[string]interface{} "Created item ID"
// @Failure 400 {object} errorResponse "Invalid input data"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 404 {object} errorResponse "List not found"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/lists/{id}/items [post]
func (h *Handler) createItem(c *gin.Context) {
	const op = "handler.item.createItem"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	listId, err := strconv.Atoi(c.Param("id"))
	if err != nil || listId <= 0 {
		newErrorResponse(c, http.StatusBadRequest, "invalid list id param")
		return
	}

	var input todo.TodoItem
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	id, err := h.services.TodoItem.Create(userId, listId, input)
	if err != nil || id <= 0 {
		if errors.Is(err, service.ErrListNotFound) {
			newErrorResponse(c, http.StatusNotFound, fmt.Errorf("%s: %w", op, err).Error())
			return
		}
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// @Summary Get All Items
// @Security ApiKeyAuth
// @Tags items
// @Description get all todo items from a list
// @ID get-all-items
// @Accept  json
// @Produce  json
// @Param id path int true "List ID"
// @Success 200 {array} todo.TodoItem "List of todo items"
// @Failure 400 {object} errorResponse "Invalid ID parameter"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/lists/{id}/items [get]
func (h *Handler) getAllItems(c *gin.Context) {
	const op = "handler.item.getAllItems"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	listId, err := strconv.Atoi(c.Param("id"))
	if err != nil || listId <= 0 {
		newErrorResponse(c, http.StatusBadRequest, "invalid list id param")
		return
	}

	items, err := h.services.TodoItem.GetAll(userId, listId)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, items)
}

// @Summary Get Item By Id
// @Security ApiKeyAuth
// @Tags items
// @Description get todo item by ID
// @ID get-item-by-id
// @Accept  json
// @Produce  json
// @Param id path int true "Item ID"
// @Success 200 {object} todo.TodoItem "Todo item"
// @Failure 400 {object} errorResponse "Invalid ID parameter"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 404 {object} errorResponse "Item not found"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/items/{id} [get]
func (h *Handler) getItemById(c *gin.Context) {
	const op = "handler.item.getItemById"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	itemId, err := strconv.Atoi(c.Param("id"))
	if err != nil || itemId <= 0 {
		newErrorResponse(c, http.StatusBadRequest, "invalid list id param")
		return
	}

	item, err := h.services.TodoItem.GetById(userId, itemId)
	if err != nil {
		if errors.Is(err, service.ErrItemNotFound) {
			newErrorResponse(c, http.StatusNotFound, fmt.Errorf("%s: %w", op, err).Error())
			return
		}
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, item)
}

// @Summary Update Item
// @Security ApiKeyAuth
// @Tags items
// @Description update todo item by ID
// @ID update-item
// @Accept  json
// @Produce  json
// @Param id path int true "Item ID"
// @Param input body todo.UpdateItemInput true "update data"
// @Success 200 {object} statusResponse "Success"
// @Failure 400 {object} errorResponse "Invalid input data"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 404 {object} errorResponse "Item not found"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/items/{id} [put]
func (h *Handler) updateItem(c *gin.Context) {
	const op = "handler.item.updateItem"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	var input todo.UpdateItemInput
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.services.TodoItem.Update(userId, id, input); err != nil {
		if errors.Is(err, service.ErrItemNotFound) {
			newErrorResponse(c, http.StatusNotFound, fmt.Errorf("%s: %w", op, err).Error())
			return
		}
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, statusResponse{"ok"})
}

// @Summary Delete Item
// @Security ApiKeyAuth
// @Tags items
// @Description delete todo item by ID
// @ID delete-item
// @Accept  json
// @Produce  json
// @Param id path int true "Item ID"
// @Success 200 {object} statusResponse "Success"
// @Failure 400 {object} errorResponse "Invalid ID parameter"
// @Failure 401 {object} errorResponse "Unauthorized"
// @Failure 404 {object} errorResponse "Item not found"
// @Failure 500 {object} errorResponse "Internal server error"
// @Router /api/v1/items/{id} [delete]
func (h *Handler) deleteItem(c *gin.Context) {
	const op = "handler.item.deleteItem"

	userId, err := getUserId(c)
	if err != nil || userId <= 0 {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	itemId, err := strconv.Atoi(c.Param("id"))
	if err != nil || itemId <= 0 {
		newErrorResponse(c, http.StatusBadRequest, "invalid list id param")
		return
	}

	err = h.services.TodoItem.Delete(userId, itemId)
	if err != nil {
		if errors.Is(err, service.ErrItemNotFound) {
			newErrorResponse(c, http.StatusNotFound, fmt.Errorf("%s: %w", op, err).Error())
			return
		}
		newErrorResponse(c, http.StatusInternalServerError, fmt.Errorf("%s: %w", op, err).Error())
		return
	}

	c.JSON(http.StatusOK, statusResponse{"ok"})
}
