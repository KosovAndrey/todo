package handler

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/KosovAndrey/todo"

	"github.com/KosovAndrey/todo/pkg/service"
	service_mocks "github.com/KosovAndrey/todo/pkg/service/mocks"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestHandler_signUp(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockAuthorization, user todo.User)

	tests := []struct {
		name                 string
		inputBody            string
		inputUser            todo.User
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:      "Ok",
			inputBody: `{"username": "username", "name": "Test Name", "password": "qwerty"}`,
			inputUser: todo.User{
				Username: "username",
				Name:     "Test Name",
				Password: "qwerty",
			},
			mockBehavior: func(s *service_mocks.MockAuthorization, user todo.User) {
				s.EXPECT().CreateUser(user).Return(1, nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"id":1}`,
		},
		{
			name:                 "Wrong Input",
			inputBody:            `{"username": "username"}`,
			inputUser:            todo.User{},
			mockBehavior:         func(s *service_mocks.MockAuthorization, user todo.User) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"invalid input body"}`,
		},
		{
			name:      "Service Error",
			inputBody: `{"username": "username", "name": "Test Name", "password": "qwerty"}`,
			inputUser: todo.User{
				Username: "username",
				Name:     "Test Name",
				Password: "qwerty",
			},
			mockBehavior: func(s *service_mocks.MockAuthorization, user todo.User) {
				s.EXPECT().CreateUser(user).Return(0, errors.New("something went wrong"))
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"message":"handler.auth.signUp: something went wrong"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockAuth, test.inputUser)

			services := &service.Service{Authorization: mockAuth}
			handler := NewHandler(services)

			r := gin.New()
			r.POST("/sign-up", handler.signUp)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/sign-up", bytes.NewBufferString(test.inputBody))
			req.Header.Set("Content-Type", "application/json")

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			require.JSONEq(t, test.expectedResponseBody, w.Body.String())
		})
	}
}

func TestHandler_signIn(t *testing.T) {
	type mockBehavior func(s *service_mocks.MockAuthorization, username, password string)

	tests := []struct {
		name                 string
		inputBody            string
		username             string
		password             string
		mockBehavior         mockBehavior
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:      "Ok",
			inputBody: `{"username": "testuser", "password": "password123"}`,
			username:  "testuser",
			password:  "password123",
			mockBehavior: func(s *service_mocks.MockAuthorization, username, password string) {
				s.EXPECT().GenerateToken(username, password).Return("test_token", nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"token":"test_token"}`,
		},
		{
			name:                 "Wrong Input",
			inputBody:            `{"username": "testuser"}`,
			username:             "",
			password:             "",
			mockBehavior:         func(s *service_mocks.MockAuthorization, username, password string) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"message":"Key: 'signInInput.Password' Error:Field validation for 'Password' failed on the 'required' tag"}`,
		},
		{
			name:      "Invalid Credentials",
			inputBody: `{"username": "testuser", "password": "wrongpassword"}`,
			username:  "testuser",
			password:  "wrongpassword",
			mockBehavior: func(s *service_mocks.MockAuthorization, username, password string) {
				s.EXPECT().GenerateToken(username, password).Return("", service.ErrInvalidCredentials)
			},
			expectedStatusCode:   http.StatusUnauthorized,
			expectedResponseBody: `{"message":"handler.auth.signIn: invalid credentials"}`,
		},
		{
			name:      "Service Error",
			inputBody: `{"username": "testuser", "password": "password123"}`,
			username:  "testuser",
			password:  "password123",
			mockBehavior: func(s *service_mocks.MockAuthorization, username, password string) {
				s.EXPECT().GenerateToken(username, password).Return("", errors.New("service error"))
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"message":"handler.auth.signIn: service error"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockAuth := service_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockAuth, test.username, test.password)

			services := &service.Service{Authorization: mockAuth}
			handler := NewHandler(services)

			r := gin.New()
			r.POST("/sign-in", handler.signIn)

			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/sign-in", bytes.NewBufferString(test.inputBody))
			req.Header.Set("Content-Type", "application/json")

			r.ServeHTTP(w, req)

			require.Equal(t, test.expectedStatusCode, w.Code)
			if test.expectedStatusCode == http.StatusBadRequest {
				require.Contains(t, w.Body.String(), test.expectedResponseBody)
			} else {
				require.JSONEq(t, test.expectedResponseBody, w.Body.String())
			}
		})
	}
}
