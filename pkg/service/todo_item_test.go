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

func TestTodoItemService_Create(t *testing.T) {
	type mockBehavior func(itemRepo *repository_mocks.MockTodoItem, listRepo *repository_mocks.MockTodoList, userId, listId int, item todo.TodoItem)

	tests := []struct {
		name          string
		userId        int
		listId        int
		inputItem     todo.TodoItem
		mockBehavior  mockBehavior
		expectedId    int
		expectedError error
	}{
		{
			name:      "success",
			userId:    1,
			listId:    1,
			inputItem: todo.TodoItem{Title: "Test Item", Description: "Test Description"},
			mockBehavior: func(itemRepo *repository_mocks.MockTodoItem, listRepo *repository_mocks.MockTodoList, userId, listId int, item todo.TodoItem) {
				list := todo.TodoList{Id: listId, Title: "Test List"}
				listRepo.EXPECT().GetById(userId, listId).Return(list, nil)
				itemRepo.EXPECT().Create(listId, item).Return(1, nil)
			},
			expectedId:    1,
			expectedError: nil,
		},
		{
			name:      "list_not_found",
			userId:    1,
			listId:    1,
			inputItem: todo.TodoItem{Title: "Test Item"},
			mockBehavior: func(itemRepo *repository_mocks.MockTodoItem, listRepo *repository_mocks.MockTodoList, userId, listId int, item todo.TodoItem) {
				listRepo.EXPECT().GetById(userId, listId).Return(todo.TodoList{}, repository.ErrListNotFound)
			},
			expectedId:    0,
			expectedError: ErrListNotFound,
		},
		{
			name:      "create_error",
			userId:    1,
			listId:    1,
			inputItem: todo.TodoItem{Title: "Test Item"},
			mockBehavior: func(itemRepo *repository_mocks.MockTodoItem, listRepo *repository_mocks.MockTodoList, userId, listId int, item todo.TodoItem) {
				list := todo.TodoList{Id: listId}
				listRepo.EXPECT().GetById(userId, listId).Return(list, nil)
				itemRepo.EXPECT().Create(listId, item).Return(0, errors.New("create error"))
			},
			expectedId:    0,
			expectedError: errors.New("create error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockItemRepo := repository_mocks.NewMockTodoItem(ctrl)
			mockListRepo := repository_mocks.NewMockTodoList(ctrl)
			test.mockBehavior(mockItemRepo, mockListRepo, test.userId, test.listId, test.inputItem)

			service := NewTodoItemService(mockItemRepo, mockListRepo)

			id, err := service.Create(test.userId, test.listId, test.inputItem)
			if test.expectedError != nil {
				require.Error(t, err)
				if errors.Is(test.expectedError, ErrListNotFound) {
					require.ErrorIs(t, err, ErrListNotFound)
				} else {
					require.Contains(t, err.Error(), test.expectedError.Error())
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expectedId, id)
			}
		})
	}
}

func TestTodoItemService_GetAll(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoItem, userId, listId int)

	tests := []struct {
		name          string
		userId        int
		listId        int
		mockBehavior  mockBehavior
		expectedItems []todo.TodoItem
		expectedError error
	}{
		{
			name:   "success",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, listId int) {
				items := []todo.TodoItem{
					{Id: 1, Title: "Item 1", Description: "Description 1", Done: false},
					{Id: 2, Title: "Item 2", Description: "Description 2", Done: true},
				}
				r.EXPECT().GetAll(userId, listId).Return(items, nil)
			},
			expectedItems: []todo.TodoItem{
				{Id: 1, Title: "Item 1", Description: "Description 1", Done: false},
				{Id: 2, Title: "Item 2", Description: "Description 2", Done: true},
			},
			expectedError: nil,
		},
		{
			name:   "empty_result",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, listId int) {
				r.EXPECT().GetAll(userId, listId).Return([]todo.TodoItem{}, nil)
			},
			expectedItems: []todo.TodoItem{},
			expectedError: nil,
		},
		{
			name:   "repository_error",
			userId: 1,
			listId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, listId int) {
				r.EXPECT().GetAll(userId, listId).Return(nil, errors.New("database error"))
			},
			expectedItems: nil,
			expectedError: errors.New("database error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoItem(ctrl)
			test.mockBehavior(mockRepo, test.userId, test.listId)

			service := NewTodoItemService(mockRepo, nil)

			items, err := service.GetAll(test.userId, test.listId)
			if test.expectedError != nil {
				require.Error(t, err)
				require.Contains(t, err.Error(), test.expectedError.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expectedItems, items)
			}
		})
	}
}

func TestTodoItemService_GetById(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoItem, userId, itemId int)

	tests := []struct {
		name          string
		userId        int
		itemId        int
		mockBehavior  mockBehavior
		expectedItem  todo.TodoItem
		expectedError error
	}{
		{
			name:   "success",
			userId: 1,
			itemId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int) {
				item := todo.TodoItem{Id: 1, Title: "Test Item", Description: "Test Description", Done: false}
				r.EXPECT().GetById(userId, itemId).Return(item, nil)
			},
			expectedItem:  todo.TodoItem{Id: 1, Title: "Test Item", Description: "Test Description", Done: false},
			expectedError: nil,
		},
		{
			name:   "item_not_found",
			userId: 1,
			itemId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int) {
				r.EXPECT().GetById(userId, itemId).Return(todo.TodoItem{}, repository.ErrItemNotFound)
			},
			expectedItem:  todo.TodoItem{},
			expectedError: ErrItemNotFound,
		},
		{
			name:   "repository_error",
			userId: 1,
			itemId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int) {
				r.EXPECT().GetById(userId, itemId).Return(todo.TodoItem{}, errors.New("database error"))
			},
			expectedItem:  todo.TodoItem{},
			expectedError: errors.New("database error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoItem(ctrl)
			test.mockBehavior(mockRepo, test.userId, test.itemId)

			service := NewTodoItemService(mockRepo, nil)

			item, err := service.GetById(test.userId, test.itemId)
			if test.expectedError != nil {
				require.Error(t, err)
				if errors.Is(test.expectedError, ErrItemNotFound) {
					require.ErrorIs(t, err, ErrItemNotFound)
				} else {
					require.Contains(t, err.Error(), test.expectedError.Error())
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expectedItem, item)
			}
		})
	}
}

func TestTodoItemService_Delete(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoItem, userId, itemId int)

	tests := []struct {
		name          string
		userId        int
		itemId        int
		mockBehavior  mockBehavior
		expectedError error
	}{
		{
			name:   "success",
			userId: 1,
			itemId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int) {
				item := todo.TodoItem{Id: itemId, Title: "Test Item"}
				r.EXPECT().GetById(userId, itemId).Return(item, nil)
				r.EXPECT().Delete(userId, itemId).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:   "item_not_found",
			userId: 1,
			itemId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int) {
				r.EXPECT().GetById(userId, itemId).Return(todo.TodoItem{}, repository.ErrItemNotFound)
			},
			expectedError: ErrItemNotFound,
		},
		{
			name:   "delete_error",
			userId: 1,
			itemId: 1,
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int) {
				item := todo.TodoItem{Id: itemId, Title: "Test Item"}
				r.EXPECT().GetById(userId, itemId).Return(item, nil)
				r.EXPECT().Delete(userId, itemId).Return(errors.New("delete error"))
			},
			expectedError: errors.New("delete error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoItem(ctrl)
			test.mockBehavior(mockRepo, test.userId, test.itemId)

			service := NewTodoItemService(mockRepo, nil)

			err := service.Delete(test.userId, test.itemId)
			if test.expectedError != nil {
				require.Error(t, err)
				if errors.Is(test.expectedError, ErrItemNotFound) {
					require.ErrorIs(t, err, ErrItemNotFound)
				} else {
					require.Contains(t, err.Error(), test.expectedError.Error())
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestTodoItemService_Update(t *testing.T) {
	type mockBehavior func(r *repository_mocks.MockTodoItem, userId, itemId int, input todo.UpdateItemInput)

	title := "Updated Title"
	done := true

	tests := []struct {
		name          string
		userId        int
		itemId        int
		input         todo.UpdateItemInput
		mockBehavior  mockBehavior
		expectedError error
	}{
		{
			name:   "success",
			userId: 1,
			itemId: 1,
			input:  todo.UpdateItemInput{Title: &title},
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int, input todo.UpdateItemInput) {
				item := todo.TodoItem{Id: itemId, Title: "Test Item"}
				r.EXPECT().GetById(userId, itemId).Return(item, nil)
				r.EXPECT().Update(userId, itemId, input).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:   "item_not_found",
			userId: 1,
			itemId: 1,
			input:  todo.UpdateItemInput{Title: &title},
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int, input todo.UpdateItemInput) {
				r.EXPECT().GetById(userId, itemId).Return(todo.TodoItem{}, repository.ErrItemNotFound)
			},
			expectedError: ErrItemNotFound,
		},
		{
			name:   "update_error",
			userId: 1,
			itemId: 1,
			input:  todo.UpdateItemInput{Done: &done},
			mockBehavior: func(r *repository_mocks.MockTodoItem, userId, itemId int, input todo.UpdateItemInput) {
				item := todo.TodoItem{Id: itemId, Title: "Test Item"}
				r.EXPECT().GetById(userId, itemId).Return(item, nil)
				r.EXPECT().Update(userId, itemId, input).Return(errors.New("update error"))
			},
			expectedError: errors.New("update error"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository_mocks.NewMockTodoItem(ctrl)
			test.mockBehavior(mockRepo, test.userId, test.itemId, test.input)

			service := NewTodoItemService(mockRepo, nil)

			err := service.Update(test.userId, test.itemId, test.input)
			if test.expectedError != nil {
				require.Error(t, err)
				if errors.Is(test.expectedError, ErrItemNotFound) {
					require.ErrorIs(t, err, ErrItemNotFound)
				} else {
					require.Contains(t, err.Error(), test.expectedError.Error())
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}
