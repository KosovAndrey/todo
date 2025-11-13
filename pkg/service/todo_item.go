package service

import (
	"errors"
	"fmt"
	"github.com/KosovAndrey/todo"

	"github.com/KosovAndrey/todo/pkg/repository"
)

type TodoItemService struct {
	repo     repository.TodoItem
	listRepo repository.TodoList
}

func NewTodoItemService(repo repository.TodoItem, listRepo repository.TodoList) *TodoItemService {
	return &TodoItemService{repo: repo, listRepo: listRepo}
}

func (s *TodoItemService) Create(userId, listId int, item todo.TodoItem) (int, error) {
	const op = "service.todo_item.Create"

	_, err := s.listRepo.GetById(userId, listId)
	if err != nil {
		if errors.Is(err, repository.ErrListNotFound) {
			return 0, fmt.Errorf("%s: %w", op, ErrListNotFound)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	id, err := s.repo.Create(listId, item)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *TodoItemService) GetAll(userId, listId int) ([]todo.TodoItem, error) {
	const op = "service.todo_item.GetAll"

	items, err := s.repo.GetAll(userId, listId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return items, nil
}

func (s *TodoItemService) GetById(userId, itemId int) (todo.TodoItem, error) {
	const op = "service.todo_item.GetById"

	item, err := s.repo.GetById(userId, itemId)
	if err != nil {
		if errors.Is(err, repository.ErrItemNotFound) {
			return item, fmt.Errorf("%s: %w", op, ErrItemNotFound)
		}
		return item, fmt.Errorf("%s: %w", op, err)
	}

	return item, nil
}

func (s *TodoItemService) Delete(userId, itemId int) error {
	const op = "service.todo_item.Delete"

	_, err := s.repo.GetById(userId, itemId)
	if err != nil {
		if errors.Is(err, repository.ErrItemNotFound) {
			return fmt.Errorf("%s: %w", op, ErrItemNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.repo.Delete(userId, itemId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *TodoItemService) Update(userId, itemId int, input todo.UpdateItemInput) error {
	const op = "service.todo_item.Update"

	_, err := s.repo.GetById(userId, itemId)
	if err != nil {
		if errors.Is(err, repository.ErrItemNotFound) {
			return fmt.Errorf("%s: %w", op, ErrItemNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.repo.Update(userId, itemId, input); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
