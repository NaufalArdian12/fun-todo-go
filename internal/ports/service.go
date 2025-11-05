package ports

import (
	"context"
	"fun-todo-go/internal/domain"
)

type TodoService interface {
	List(ctx context.Context) ([]domain.Todo, error)
	Create(ctx context.Context, in domain.Todo) (domain.Todo, error)
	UpdateStatus(ctx context.Context, id uint, s domain.Status) (domain.Todo, error)
	Delete(ctx context.Context, id uint) error
}
