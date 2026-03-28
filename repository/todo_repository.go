package repository

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/fastwork/htmx-todo/model"
)

var ErrNotFound = errors.New("todo not found")

type TodoRepository interface {
	FindAll(ctx context.Context) ([]model.Todo, error)
	FindByID(ctx context.Context, id int) (model.Todo, error)
	Create(ctx context.Context, todo model.Todo) (model.Todo, error)
	Update(ctx context.Context, todo model.Todo) (model.Todo, error)
	Delete(ctx context.Context, id int) error
}

type inMemoryTodoRepo struct {
	mu      sync.RWMutex
	todos   []model.Todo
	counter int
}

func NewInMemoryTodoRepository() TodoRepository {
	now := time.Now()
	repo := &inMemoryTodoRepo{
		counter: 3,
		todos: []model.Todo{
			{ID: 1, Title: "Read the HTMX documentation", Done: true, CreatedAt: now, UpdatedAt: now},
			{ID: 2, Title: "Build a todo app with Go + Fiber", Done: false, CreatedAt: now, UpdatedAt: now},
			{ID: 3, Title: "Ship something this week", Done: false, CreatedAt: now, UpdatedAt: now},
		},
	}
	return repo
}

func (r *inMemoryTodoRepo) FindAll(_ context.Context) ([]model.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Todo, len(r.todos))
	copy(result, r.todos)
	return result, nil
}

func (r *inMemoryTodoRepo) FindByID(_ context.Context, id int) (model.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, t := range r.todos {
		if t.ID == id {
			return t, nil
		}
	}
	return model.Todo{}, ErrNotFound
}

func (r *inMemoryTodoRepo) Create(_ context.Context, todo model.Todo) (model.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counter++
	todo.ID = r.counter
	r.todos = append(r.todos, todo)
	return todo, nil
}

func (r *inMemoryTodoRepo) Update(_ context.Context, todo model.Todo) (model.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, t := range r.todos {
		if t.ID == todo.ID {
			r.todos[i] = todo
			return todo, nil
		}
	}
	return model.Todo{}, ErrNotFound
}

func (r *inMemoryTodoRepo) Delete(_ context.Context, id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, t := range r.todos {
		if t.ID == id {
			r.todos = append(r.todos[:i], r.todos[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}
