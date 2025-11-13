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

func TestHandler_createList(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoList, userId int, list todo.TodoList)

	tests := []struct {
		name                 string
		userId               int
		inputBody            string
		inputList            todo.TodoList
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:      "Ok",
			userId:    1,
			inputBody: `{"title": "Test List", "description": "Test Description"}`,
			inputList: todo.TodoList{
				Title:       "Test List",
				Description: "Test Description",
			},
			mockBehavior: func(s *service_mocks.MockTodoList, userId int, list todo.TodoList) {
				s.EXPECT().Create(userId, list).Return(1, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"id":1}`,
		},
		{
			name:                 "Wrong Input",
			userId:               1,
			inputBody:            `{"description": "Test Description"}`,
			inputList:            todo.TodoList{},
			mockBehavior:         func(s *service_mocks.MockTodoList, userId int, list todo.TodoList) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"Key: 'TodoList.Title' Error:Field validation for 'Title' failed on the 'required' tag"}`,
		},
		{
			name:      "Service Error",
			userId:    1,
			inputBody: `{"title": "Test List", "description": "Test Description"}`,
			inputList: todo.TodoList{
				Title:       "Test List",
				Description: "Test Description",
			},
			mockBehavior: func(s *service_mocks.MockTodoList, userId int, list todo.TodoList) {
				s.EXPECT().Create(userId, list).Return(0, errors.New("service error"))
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"message":"handler.list.createList: service error"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoList := service_mocks.NewMockTodoList(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoList, test.userId, test.inputList)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoList:      mockTodoList,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.POST("/lists", handler.createList)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/lists", bytes.NewBufferString(test.inputBody))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			if test.expectedStatusCode == http.StatusBadRequest {
				require.Contains(t, w.Body.String(), "required")
			} else {
				require.JSONEq(t, test.expectedResponseBody, w.Body.String())
			}
		})
	}
}

func TestHandler_getAllLists(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoList, userId int)

	tests := []struct {
		name                 string
		userId               int
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:   "Ok",
			userId: 1,
			mockBehavior: func(s *service_mocks.MockTodoList, userId int) {
				lists := []todo.TodoList{
					{Id: 1, Title: "List 1", Description: "Description 1"},
					{Id: 2, Title: "List 2", Description: "Description 2"},
				}
				s.EXPECT().GetAll(userId).Return(lists, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"data":[{"id":1,"title":"List 1","description":"Description 1"},{"id":2,"title":"List 2","description":"Description 2"}]}`,
		},
		{
			name:   "Empty Result",
			userId: 1,
			mockBehavior: func(s *service_mocks.MockTodoList, userId int) {
				s.EXPECT().GetAll(userId).Return([]todo.TodoList{}, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"data":[]}`,
		},
		{
			name:   "Service Error",
			userId: 1,
			mockBehavior: func(s *service_mocks.MockTodoList, userId int) {
				s.EXPECT().GetAll(userId).Return(nil, errors.New("service error"))
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"message":"handler.list.getAllLists: service error"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoList := service_mocks.NewMockTodoList(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoList, test.userId)

			// Создаем валидный токен для middleware
			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoList:      mockTodoList,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.GET("/lists", handler.getAllLists)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/lists", nil)
			req.Header.Set("Authorization", "Bearer "+token)

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			require.JSONEq(t, test.expectedResponseBody, w.Body.String())
		})
	}
}

func TestHandler_getListById(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoList, userId, listId int)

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
			mockBehavior: func(s *service_mocks.MockTodoList, userId, listId int) {
				list := todo.TodoList{Id: listId, Title: "Test List", Description: "Test Description"}
				s.EXPECT().GetById(userId, listId).Return(list, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"id":1,"title":"Test List","description":"Test Description"}`,
		},
		{
			name:                 "Invalid ID",
			userId:               1,
			listId:               0,
			mockBehavior:         func(s *service_mocks.MockTodoList, userId, listId int) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"invalid id param"}`,
		},
		{
			name:   "List Not Found",
			userId: 1,
			listId: 1,
			mockBehavior: func(s *service_mocks.MockTodoList, userId, listId int) {
				s.EXPECT().GetById(userId, listId).Return(todo.TodoList{}, service.ErrListNotFound)
			},
			expectedStatusCode:   http.StatusNotFound,
			expectedResponseBody: `{"message":"handler.list.getListById: list not found"}`,
		},
		{
			name:   "Service Error",
			userId: 1,
			listId: 1,
			mockBehavior: func(s *service_mocks.MockTodoList, userId, listId int) {
				s.EXPECT().GetById(userId, listId).Return(todo.TodoList{}, errors.New("service error"))
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"message":"handler.list.getListById: service error"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoList := service_mocks.NewMockTodoList(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoList, test.userId, test.listId)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoList:      mockTodoList,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.GET("/lists/:id", handler.getListById)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/lists/"+strconv.Itoa(test.listId), nil)
			req.Header.Set("Authorization", "Bearer "+token)

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			if test.expectedStatusCode == http.StatusBadRequest && test.listId == 0 {
				// Для невалидного ID может быть ошибка парсинга
				require.Contains(t, w.Body.String(), "invalid id param")
			} else {
				require.JSONEq(t, test.expectedResponseBody, w.Body.String())
			}
		})
	}
}

func TestHandler_updateList(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput)

	title := "Updated Title"

	tests := []struct {
		name                 string
		userId               int
		listId               int
		inputBody            string
		input                todo.UpdateListInput
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:      "Ok",
			userId:    1,
			listId:    1,
			inputBody: `{"title": "Updated Title"}`,
			input:     todo.UpdateListInput{Title: &title},
			mockBehavior: func(s *service_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput) {
				s.EXPECT().Update(userId, listId, input).Return(nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"status":"ok"}`,
		},
		{
			name:      "List Not Found",
			userId:    1,
			listId:    1,
			inputBody: `{"title": "Updated Title"}`,
			input:     todo.UpdateListInput{Title: &title},
			mockBehavior: func(s *service_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput) {
				s.EXPECT().Update(userId, listId, input).Return(service.ErrListNotFound)
			},
			expectedStatusCode:   http.StatusNotFound,
			expectedResponseBody: `{"message":"handler.list.updateList: list not found"}`,
		},
		{
			name:                 "Invalid ID",
			userId:               1,
			listId:               0,
			inputBody:            `{"title": "Updated Title"}`,
			input:                todo.UpdateListInput{Title: &title},
			mockBehavior:         func(s *service_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"invalid id param"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoList := service_mocks.NewMockTodoList(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoList, test.userId, test.listId, test.input)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoList:      mockTodoList,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.PUT("/lists/:id", handler.updateList)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("PUT", "/lists/"+strconv.Itoa(test.listId), bytes.NewBufferString(test.inputBody))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			require.JSONEq(t, test.expectedResponseBody, w.Body.String())
		})
	}
}

func TestHandler_deleteList(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockTodoList, userId, listId int)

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
			mockBehavior: func(s *service_mocks.MockTodoList, userId, listId int) {
				s.EXPECT().Delete(userId, listId).Return(nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"status":"ok"}`,
		},
		{
			name:   "List Not Found",
			userId: 1,
			listId: 1,
			mockBehavior: func(s *service_mocks.MockTodoList, userId, listId int) {
				s.EXPECT().Delete(userId, listId).Return(service.ErrListNotFound)
			},
			expectedStatusCode:   http.StatusNotFound,
			expectedResponseBody: `{"message":"handler.list.deleteList: list not found"}`,
		},
		{
			name:                 "Invalid ID",
			userId:               1,
			listId:               0,
			mockBehavior:         func(s *service_mocks.MockTodoList, userId, listId int) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"invalid id param"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTodoList := service_mocks.NewMockTodoList(ctrl)
			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockTodoList, test.userId, test.listId)

			token, _ := createTestToken(test.userId, mockAuth)

			services := &service.Service{
				TodoList:      mockTodoList,
				Authorization: mockAuth,
			}
			handler := NewHandler(services)

			r := gin.New()
			r.Use(handler.userIdentity)
			r.DELETE("/lists/:id", handler.deleteList)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("DELETE", "/lists/"+strconv.Itoa(test.listId), nil)
			req.Header.Set("Authorization", "Bearer "+token)

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			require.JSONEq(t, test.expectedResponseBody, w.Body.String())
		})
	}
}

func createTestToken(userId int, mockAuth *service_mocks.MockAuthorization) (string, error) {
	token := "test_token_" + strconv.Itoa(userId)
	mockAuth.EXPECT().ParseToken(token).Return(userId, nil).AnyTimes()
	return token, nil
}
