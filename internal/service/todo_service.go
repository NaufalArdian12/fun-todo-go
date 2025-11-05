package service

import (
	"context"
	"errors"
	"strings"

	"fun-todo-go/internal/domain"
	"fun-todo-go/internal/ports"
)

type TodoService struct {
	repo ports.TodoRepository
}

func NewTodoService(r ports.TodoRepository) *TodoService {
	return &TodoService{repo: r}
}

func (s *TodoService) List(ctx context.Context) ([]domain.Todo, error) {
	return s.repo.List(ctx)
}

func (s *TodoService) Create(ctx context.Context, in domain.Todo) (domain.Todo, error) {
	in.Title = strings.TrimSpace(in.Title)
	if len(in.Title) < 3 {
		return in, errors.New("title must be at least 3 chars")
	}
	if in.Priority < 0 || in.Priority > 3 {
		return in, errors.New("priority must be 0..3")
	}
	if in.Status == "" {
		in.Status = domain.StatusTodo
	}
	if err := s.repo.Create(ctx, &in); err != nil {
		return in, err
	}
	return in, nil
}

func (s *TodoService) UpdateStatus(ctx context.Context, id uint, status domain.Status) (domain.Todo, error) {
	switch status {
	case domain.StatusTodo, domain.StatusDoing, domain.StatusDone:
	default:
		return domain.Todo{}, errors.New("invalid status")
	}
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return t, err
	}
	t.Status = status
	if err := s.repo.Update(ctx, &t); err != nil {
		return t, err
	}
	return t, nil
}

func (s *TodoService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
