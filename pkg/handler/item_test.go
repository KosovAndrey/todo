package handler

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/KosovAndrey/todo"

	"github.com/KosovAndrey/todo/pkg/service"
	service_mocks "github.com/KosovAndrey/todo/pkg/service/mocks"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestHandler_createItem(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoItem, userId, listId int, item todo.TodoItem)

	tests := []struct {
		name                 string
		userId               int
		listId               int
		inputBody            string
		inputItem            todo.TodoItem
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:      "Ok",
			userId:    1,
			listId:    1,
			inputBody: `{"title": "Test Item", "description": "Test Description"}`,
			inputItem: todo.TodoItem{
				Title:       "Test Item",
				Description: "Test Description",
			},
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, listId int, item todo.TodoItem) {
				s.EXPECT().Create(userId, listId, item).Return(1, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"id":1}`,
		},
		{
			name:                 "Wrong Input",
			userId:               1,
			listId:               1,
			inputBody:            `{"description": "Test Description"}`,
			inputItem:            todo.TodoItem{},
			mockBehavior:         func(s *service_mocks.MockTodoItem, userId, listId int, item todo.TodoItem) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"Key: 'TodoItem.Title' Error:Field validation for 'Title' failed on the 'required' tag"}`,
		},
		{
			name:      "List Not Found",
			userId:    1,
			listId:    1,
			inputBody: `{"title": "Test Item"}`,
			inputItem: todo.TodoItem{Title: "Test Item"},
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, listId int, item todo.TodoItem) {
				s.EXPECT().Create(userId, listId, item).Return(0, service.ErrListNotFound)
			},
			expectedStatusCode:   http.StatusNotFound,
			expectedResponseBody: `{"message":"handler.item.createItem: list not found"}`,
		},
		{
			name:                 "Invalid List ID",
			userId:               1,
			listId:               0,
			inputBody:            `{"title": "Test Item"}`,
			inputItem:            todo.TodoItem{},
			mockBehavior:         func(s *service_mocks.MockTodoItem, userId, listId int, item todo.TodoItem) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"invalid list id param"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoItem := service_mocks.NewMockTodoItem(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoItem, test.userId, test.listId, test.inputItem)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoItem:      mockTodoItem,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.POST("/lists/:id/items", handler.createItem)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/lists/"+strconv.Itoa(test.listId)+"/items", bytes.NewBufferString(test.inputBody))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			if test.expectedStatusCode == http.StatusBadRequest && test.listId == 0 {
				require.Contains(t, w.Body.String(), "invalid list id param")
			} else if test.expectedStatusCode == http.StatusBadRequest {
				require.Contains(t, w.Body.String(), "required")
			} else {
				require.JSONEq(t, test.expectedResponseBody, w.Body.String())
			}
		})
	}
}

func TestHandler_getAllItems(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoItem, userId, listId int)

	tests := []struct {
		name                 string
		userId               int
		listId               int
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:   "Ok",
			userId: 1,
			listId: 1,
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, listId int) {
				items := []todo.TodoItem{
					{Id: 1, Title: "Item 1", Description: "Description 1", Done: false},
					{Id: 2, Title: "Item 2", Description: "Description 2", Done: true},
				}
				s.EXPECT().GetAll(userId, listId).Return(items, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `[{"id":1,"title":"Item 1","description":"Description 1","done":false},{"id":2,"title":"Item 2","description":"Description 2","done":true}]`,
		},
		{
			name:   "Empty Result",
			userId: 1,
			listId: 1,
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, listId int) {
				s.EXPECT().GetAll(userId, listId).Return([]todo.TodoItem{}, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `[]`,
		},
		{
			name:   "Service Error",
			userId: 1,
			listId: 1,
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, listId int) {
				s.EXPECT().GetAll(userId, listId).Return(nil, errors.New("service error"))
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"message":"handler.item.getAllItems: service error"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoItem := service_mocks.NewMockTodoItem(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoItem, test.userId, test.listId)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoItem:      mockTodoItem,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.GET("/lists/:id/items", handler.getAllItems)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/lists/"+strconv.Itoa(test.listId)+"/items", nil)
			req.Header.Set("Authorization", "Bearer "+token)

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			require.JSONEq(t, test.expectedResponseBody, w.Body.String())
		})
	}
}

func TestHandler_getItemById(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoItem, userId, itemId int)

	tests := []struct {
		name                 string
		userId               int
		itemId               int
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:   "Ok",
			userId: 1,
			itemId: 1,
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, itemId int) {
				item := todo.TodoItem{Id: itemId, Title: "Test Item", Description: "Test Description", Done: false}
				s.EXPECT().GetById(userId, itemId).Return(item, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"id":1,"title":"Test Item","description":"Test Description","done":false}`,
		},
		{
			name:   "Item Not Found",
			userId: 1,
			itemId: 1,
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, itemId int) {
				s.EXPECT().GetById(userId, itemId).Return(todo.TodoItem{}, service.ErrItemNotFound)
			},
			expectedStatusCode:   http.StatusNotFound,
			expectedResponseBody: `{"message":"handler.item.getItemById: item not found"}`,
		},
		{
			name:                 "Invalid ID",
			userId:               1,
			itemId:               0,
			mockBehavior:         func(s *service_mocks.MockTodoItem, userId, itemId int) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"invalid list id param"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoItem := service_mocks.NewMockTodoItem(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoItem, test.userId, test.itemId)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoItem:      mockTodoItem,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.GET("/items/:id", handler.getItemById)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/items/"+strconv.Itoa(test.itemId), nil)
			req.Header.Set("Authorization", "Bearer "+token)

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			require.JSONEq(t, test.expectedResponseBody, w.Body.String())
		})
	}
}

func TestHandler_updateItem(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoItem, userId, itemId int, input todo.UpdateItemInput)

	title := "Updated Title"
	done := true

	tests := []struct {
		name                 string
		userId               int
		itemId               int
		inputBody            string
		input                todo.UpdateItemInput
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:      "Ok",
			userId:    1,
			itemId:    1,
			inputBody: `{"title": "Updated Title"}`,
			input:     todo.UpdateItemInput{Title: &title},
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, itemId int, input todo.UpdateItemInput) {
				s.EXPECT().Update(userId, itemId, input).Return(nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"status":"ok"}`,
		},
		{
			name:      "Item Not Found",
			userId:    1,
			itemId:    1,
			inputBody: `{"done": true}`,
			input:     todo.UpdateItemInput{Done: &done},
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, itemId int, input todo.UpdateItemInput) {
				s.EXPECT().Update(userId, itemId, input).Return(service.ErrItemNotFound)
			},
			expectedStatusCode:   http.StatusNotFound,
			expectedResponseBody: `{"message":"handler.item.updateItem: item not found"}`,
		},
		{
			name:                 "Invalid ID",
			userId:               1,
			itemId:               0,
			inputBody:            `{"title": "Updated Title"}`,
			input:                todo.UpdateItemInput{Title: &title},
			mockBehavior:         func(s *service_mocks.MockTodoItem, userId, itemId int, input todo.UpdateItemInput) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"invalid id param"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoItem := service_mocks.NewMockTodoItem(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoItem, test.userId, test.itemId, test.input)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoItem:      mockTodoItem,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.PUT("/items/:id", handler.updateItem)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("PUT", "/items/"+strconv.Itoa(test.itemId), bytes.NewBufferString(test.inputBody))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			require.JSONEq(t, test.expectedResponseBody, w.Body.String())
		})
	}
}

func TestHandler_deleteItem(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoItem, userId, itemId int)

	tests := []struct {
		name                 string
		userId               int
		itemId               int
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:   "Ok",
			userId: 1,
			itemId: 1,
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, itemId int) {
				s.EXPECT().Delete(userId, itemId).Return(nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"status":"ok"}`,
		},
		{
			name:   "Item Not Found",
			userId: 1,
			itemId: 1,
			mockBehavior: func(s *service_mocks.MockTodoItem, userId, itemId int) {
				s.EXPECT().Delete(userId, itemId).Return(service.ErrItemNotFound)
			},
			expectedStatusCode:   http.StatusNotFound,
			expectedResponseBody: `{"message":"handler.item.deleteItem: item not found"}`,
		},
		{
			name:                 "Invalid ID",
			userId:               1,
			itemId:               0,
			mockBehavior:         func(s *service_mocks.MockTodoItem, userId, itemId int) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"invalid list id param"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoItem := service_mocks.NewMockTodoItem(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoItem, test.userId, test.itemId)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoItem:      mockTodoItem,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.DELETE("/items/:id", handler.deleteItem)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("DELETE", "/items/"+strconv.Itoa(test.itemId), nil)
			req.Header.Set("Authorization", "Bearer "+token)

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			require.JSONEq(t, test.expectedResponseBody, w.Body.String())
		})
	}
}
