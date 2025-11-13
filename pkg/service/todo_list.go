package service

import (
	"errors"
	"fmt"
	"github.com/KosovAndrey/todo"

	"github.com/KosovAndrey/todo/pkg/repository"
)

type TodoListService struct {
	repo repository.TodoList
}

func NewTodoListService(repo repository.TodoList) *TodoListService {
	return &TodoListService{repo: repo}
}

func (s *TodoListService) Create(userId int, list todo.TodoList) (int, error) {
	const op = "service.todo_list.Create"

	id, err := s.repo.Create(userId, list)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *TodoListService) GetAll(userId int) ([]todo.TodoList, error) {
	const op = "service.todo_list.GetAll"

	lists, err := s.repo.GetAll(userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lists, nil
}

func (s *TodoListService) GetById(userId, listId int) (todo.TodoList, error) {
	const op = "service.todo_list.GetById"

	list, err := s.repo.GetById(userId, listId)
	if err != nil {
		if errors.Is(err, repository.ErrListNotFound) {
			return list, fmt.Errorf("%s: %w", op, ErrListNotFound)
		}
		return list, fmt.Errorf("%s: %w", op, err)
	}

	return list, nil
}

func (s *TodoListService) Delete(userId, listId int) error {
	const op = "service.todo_list.Delete"

	_, err := s.repo.GetById(userId, listId)
	if err != nil {
		if errors.Is(err, repository.ErrListNotFound) {
			return fmt.Errorf("%s: %w", op, ErrListNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.repo.Delete(userId, listId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *TodoListService) Update(userId, listId int, input todo.UpdateListInput) error {
	const op = "service.todo_list.Update"

	if err := input.Validate(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	_, err := s.repo.GetById(userId, listId)
	if err != nil {
		if errors.Is(err, repository.ErrListNotFound) {
			return fmt.Errorf("%s: %w", op, ErrListNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.repo.Update(userId, listId, input); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
