package repo

import (
	"context"
	"errors"
	"sync"
	"time"

	"fun-todo-go/internal/domain"
)

type MemoryTodo struct {
	mu    sync.RWMutex
	next  uint
	items map[uint]domain.Todo
}

func NewMemoryTodo() *MemoryTodo {
	return &MemoryTodo{
		next:  1,
		items: map[uint]domain.Todo{},
	}
}

func (m *MemoryTodo) List(ctx context.Context) ([]domain.Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Todo, 0, len(m.items))
	for _, v := range m.items {
		out = append(out, v)
	}
	return out, nil
}

func (m *MemoryTodo) Get(ctx context.Context, id uint) (domain.Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.items[id]
	if !ok {
		return domain.Todo{}, errors.New("not found")
	}
	return v, nil
}

func (m *MemoryTodo) Create(ctx context.Context, t *domain.Todo) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	t.ID = m.next
	m.next++
	if t.Status == "" {
		t.Status = domain.StatusTodo
	}
	t.CreatedAt = now
	t.UpdatedAt = now
	m.items[t.ID] = *t
	return nil
}

func (m *MemoryTodo) Update(ctx context.Context, t *domain.Todo) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.items[t.ID]
	if !ok {
		return errors.New("not found")
	}
	t.UpdatedAt = time.Now()
	m.items[t.ID] = *t
	return nil
}

func (m *MemoryTodo) Delete(ctx context.Context, id uint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}
