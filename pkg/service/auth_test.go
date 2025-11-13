package service

import (
	"errors"
	"testing"

	"github.com/KosovAndrey/todo"

	"github.com/KosovAndrey/todo/pkg/repository"
	repository_mocks "github.com/KosovAndrey/todo/pkg/repository/mocks"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestAuthService_CreateUser(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockAuthorization, user todo.User)

	tests := []struct {
		name          string
		inputUser     todo.User
		mockBehavior  mockBehavior
		expectedId    int
		expectedError error
	}{
		{
			name: "success",
			inputUser: todo.User{
				Name:     "Test User",
				Username: "testuser",
				Password: "password123",
			},
			mockBehavior: func(r *repository_mocks.MockAuthorization, user todo.User) {
				r.EXPECT().CreateUser(gomock.Any()).DoAndReturn(func(u todo.User) (int, error) {
					require.NotEqual(t, "password123", u.Password, "password should be hashed")
					return 1, nil
				})
			},
			expectedId:    1,
			expectedError: nil,
		},
		{
			name: "repository_error",
			inputUser: todo.User{
				Name:     "Test User",
				Username: "testuser",
				Password: "password123",
			},
			mockBehavior: func(r *repository_mocks.MockAuthorization, user todo.User) {
				r.EXPECT().CreateUser(gomock.Any()).Return(0, errors.New("database error"))
			},
			expectedId:    0,
			expectedError: errors.New("database error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockRepo, test.inputUser)

			service := NewAuthService(mockRepo)

			id, err := service.CreateUser(test.inputUser)
			if test.expectedError != nil {
				require.Error(t, err)
				require.Contains(t, err.Error(), test.expectedError.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expectedId, id)
			}
		})
	}
}

func TestAuthService_GenerateToken(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockAuthorization, username, password string)

	tests := []struct {
		name          string
		username      string
		password      string
		mockBehavior  mockBehavior
		expectedError error
	}{
		{
			name:     "success",
			username: "testuser",
			password: "password123",
			mockBehavior: func(r *repository_mocks.MockAuthorization, username, password string) {
				user := todo.User{Id: 1, Username: username}
				r.EXPECT().GetUser(username, gomock.Any()).DoAndReturn(func(u, p string) (todo.User, error) {
					require.NotEqual(t, "password123", p, "password should be hashed")
					return user, nil
				})
			},
			expectedError: nil,
		},
		{
			name:     "user_not_found",
			username: "testuser",
			password: "password123",
			mockBehavior: func(r *repository_mocks.MockAuthorization, username, password string) {
				r.EXPECT().GetUser(username, gomock.Any()).Return(todo.User{}, repository.ErrUserNotFound)
			},
			expectedError: ErrInvalidCredentials,
		},
		{
			name:     "repository_error",
			username: "testuser",
			password: "password123",
			mockBehavior: func(r *repository_mocks.MockAuthorization, username, password string) {
				r.EXPECT().GetUser(username, gomock.Any()).Return(todo.User{}, errors.New("database error"))
			},
			expectedError: errors.New("database error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockAuthorization(ctrl)
			test.mockBehavior(mockRepo, test.username, test.password)

			service := NewAuthService(mockRepo)

			token, err := service.GenerateToken(test.username, test.password)
			if test.expectedError != nil {
				require.Error(t, err)
				if errors.Is(test.expectedError, ErrInvalidCredentials) {
					require.ErrorIs(t, err, ErrInvalidCredentials)
				} else {
					require.Contains(t, err.Error(), test.expectedError.Error())
				}
				require.Empty(t, token)
			} else {
				require.NoError(t, err)
				require.NotEmpty(t, token)
			}
		})
	}
}

func TestAuthService_ParseToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository_mocks.NewMockAuthorization(ctrl)
	service := NewAuthService(mockRepo)

	username := "testuser"
	password := "password123"
	user := todo.User{Id: 1, Username: username}
	mockRepo.EXPECT().GetUser(username, gomock.Any()).Return(user, nil)

	token, err := service.GenerateToken(username, password)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	t.Run("success", func(t *testing.T) {
		userId, err := service.ParseToken(token)
		require.NoError(t, err)
		require.Equal(t, 1, userId)
	})

	t.Run("invalid_token", func(t *testing.T) {
		userId, err := service.ParseToken("invalid_token")
		require.Error(t, err)
		require.Equal(t, 0, userId)
		require.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("empty_token", func(t *testing.T) {
		userId, err := service.ParseToken("")
		require.Error(t, err)
		require.Equal(t, 0, userId)
	})
}
