package ports

import (
	"context"
	"fun-todo-go/internal/domain"
)

type TodoRepository interface {
	List(ctx context.Context) ([]domain.Todo, error)
	Get(ctx context.Context, id uint) (domain.Todo, error)
	Create(ctx context.Context, t *domain.Todo) error
	Update(ctx context.Context, t *domain.Todo) error
	Delete(ctx context.Context, id uint) error
}
												