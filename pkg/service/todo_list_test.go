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

func TestTodoListService_Create(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoList, userId int, list todo.TodoList)

	tests := []struct {
		name          string
		userId        int
		inputList     todo.TodoList
		mockBehavior  mockBehavior
		expectedId    int
		expectedError error
	}{
		{
			name:      "success",
			userId:    1,
			inputList: todo.TodoList{Title: "Test List", Description: "Test Description"},
			mockBehavior: func(r *repository_mocks.MockTodoList, userId int, list todo.TodoList) {
				r.EXPECT().Create(userId, list).Return(1, nil)
			},
			expectedId:    1,
			expectedError: nil,
		},
		{
			name:      "repository_error",
			userId:    1,
			inputList: todo.TodoList{Title: "Test List", Description: "Test Description"},
			mockBehavior: func(r *repository_mocks.MockTodoList, userId int, list todo.TodoList) {
				r.EXPECT().Create(userId, list).Return(0, errors.New("database error"))
			},
			expectedId:    0,
			expectedError: errors.New("database error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoList(ctrl)
			test.mockBehavior(mockRepo, test.userId, test.inputList)

			service := NewTodoListService(mockRepo)

			id, err := service.Create(test.userId, test.inputList)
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

func TestTodoListService_GetAll(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoList, userId int)

	tests := []struct {
		name          string
		userId        int
		mockBehavior  mockBehavior
		expectedLists []todo.TodoList
		expectedError error
	}{
		{
			name:   "success",
			userId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId int) {
				lists := []todo.TodoList{
					{Id: 1, Title: "List 1", Description: "Description 1"},
					{Id: 2, Title: "List 2", Description: "Description 2"},
				}
				r.EXPECT().GetAll(userId).Return(lists, nil)
			},
			expectedLists: []todo.TodoList{
				{Id: 1, Title: "List 1", Description: "Description 1"},
				{Id: 2, Title: "List 2", Description: "Description 2"},
			},
			expectedError: nil,
		},
		{
			name:   "empty_result",
			userId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId int) {
				r.EXPECT().GetAll(userId).Return([]todo.TodoList{}, nil)
			},
			expectedLists: []todo.TodoList{},
			expectedError: nil,
		},
		{
			name:   "repository_error",
			userId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId int) {
				r.EXPECT().GetAll(userId).Return(nil, errors.New("database error"))
			},
			expectedLists: nil,
			expectedError: errors.New("database error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoList(ctrl)
			test.mockBehavior(mockRepo, test.userId)

			service := NewTodoListService(mockRepo)

			lists, err := service.GetAll(test.userId)
			if test.expectedError != nil {
				require.Error(t, err)
				require.Contains(t, err.Error(), test.expectedError.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expectedLists, lists)
			}
		})
	}
}

func TestTodoListService_GetById(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoList, userId, listId int)

	tests := []struct {
		name          string
		userId        int
		listId        int
		mockBehavior  mockBehavior
		expectedList  todo.TodoList
		expectedError error
	}{
		{
			name:   "success",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int) {
				list := todo.TodoList{Id: 1, Title: "Test List", Description: "Test Description"}
				r.EXPECT().GetById(userId, listId).Return(list, nil)
			},
			expectedList:  todo.TodoList{Id: 1, Title: "Test List", Description: "Test Description"},
			expectedError: nil,
		},
		{
			name:   "list_not_found",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int) {
				r.EXPECT().GetById(userId, listId).Return(todo.TodoList{}, repository.ErrListNotFound)
			},
			expectedList:  todo.TodoList{},
			expectedError: ErrListNotFound,
		},
		{
			name:   "repository_error",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int) {
				r.EXPECT().GetById(userId, listId).Return(todo.TodoList{}, errors.New("database error"))
			},
			expectedList:  todo.TodoList{},
			expectedError: errors.New("database error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoList(ctrl)
			test.mockBehavior(mockRepo, test.userId, test.listId)

			service := NewTodoListService(mockRepo)

			list, err := service.GetById(test.userId, test.listId)
			if test.expectedError != nil {
				require.Error(t, err)
				if errors.Is(test.expectedError, ErrListNotFound) {
					require.ErrorIs(t, err, ErrListNotFound)
				} else {
					require.Contains(t, err.Error(), test.expectedError.Error())
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expectedList, list)
			}
		})
	}
}

func TestTodoListService_Delete(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoList, userId, listId int)

	tests := []struct {
		name          string
		userId        int
		listId        int
		mockBehavior  mockBehavior
		expectedError error
	}{
		{
			name:   "success",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int) {
				list := todo.TodoList{Id: 1, Title: "Test List"}
				r.EXPECT().GetById(userId, listId).Return(list, nil)
				r.EXPECT().Delete(userId, listId).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:   "list_not_found",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int) {
				r.EXPECT().GetById(userId, listId).Return(todo.TodoList{}, repository.ErrListNotFound)
			},
			expectedError: ErrListNotFound,
		},
		{
			name:   "delete_error",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int) {
				list := todo.TodoList{Id: 1, Title: "Test List"}
				r.EXPECT().GetById(userId, listId).Return(list, nil)
				r.EXPECT().Delete(userId, listId).Return(errors.New("delete error"))
			},
			expectedError: errors.New("delete error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoList(ctrl)
			test.mockBehavior(mockRepo, test.userId, test.listId)

			service := NewTodoListService(mockRepo)

			err := service.Delete(test.userId, test.listId)
			if test.expectedError != nil {
				require.Error(t, err)
				if errors.Is(test.expectedError, ErrListNotFound) {
					require.ErrorIs(t, err, ErrListNotFound)
				} else {
					require.Contains(t, err.Error(), test.expectedError.Error())
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestTodoListService_Update(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput)

	title := "Updated Title"
	description := "Updated Description"

	tests := []struct {
		name          string
		userId        int
		listId        int
		input         todo.UpdateListInput
		mockBehavior  mockBehavior
		expectedError error
	}{
		{
			name:   "success",
			userId: 1,
			listId: 1,
			input:  todo.UpdateListInput{Title: &title},
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput) {
				list := todo.TodoList{Id: 1, Title: "Test List"}
				r.EXPECT().GetById(userId, listId).Return(list, nil)
				r.EXPECT().Update(userId, listId, input).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:   "list_not_found",
			userId: 1,
			listId: 1,
			input:  todo.UpdateListInput{Title: &title},
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput) {
				r.EXPECT().GetById(userId, listId).Return(todo.TodoList{}, repository.ErrListNotFound)
			},
			expectedError: ErrListNotFound,
		},
		{
			name:   "invalid_input",
			userId: 1,
			listId: 1,
			input:  todo.UpdateListInput{},
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput) {
				// Не должно вызываться, так как валидация не пройдет
			},
			expectedError: todo.ErrUpdateStructureEmpty,
		},
		{
			name:   "update_error",
			userId: 1,
			listId: 1,
			input:  todo.UpdateListInput{Title: &title, Description: &description},
			mockBehavior: func(r *repository_mocks.MockTodoList, userId, listId int, input todo.UpdateListInput) {
				list := todo.TodoList{Id: 1, Title: "Test List"}
				r.EXPECT().GetById(userId, listId).Return(list, nil)
				r.EXPECT().Update(userId, listId, input).Return(errors.New("update error"))
			},
			expectedError: errors.New("update error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoList(ctrl)
			test.mockBehavior(mockRepo, test.userId, test.listId, test.input)

			service := NewTodoListService(mockRepo)

			err := service.Update(test.userId, test.listId, test.input)
			if test.expectedError != nil {
				require.Error(t, err)
				if errors.Is(test.expectedError, ErrListNotFound) || errors.Is(test.expectedError, todo.ErrUpdateStructureEmpty) {
					require.ErrorIs(t, err, test.expectedError)
				} else {
					require.Contains(t, err.Error(), test.expectedError.Error())
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}
