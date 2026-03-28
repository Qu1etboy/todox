package repository

import (
	"sync"
	"time"

	"github.com/fastwork/htmx-todo/model"
)

type TodoRepository interface {
	FindAll() []model.Todo
	FindByID(id int) (model.Todo, bool)
	Create(todo model.Todo) model.Todo
	Update(todo model.Todo) (model.Todo, bool)
	Delete(id int) bool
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

func (r *inMemoryTodoRepo) FindAll() []model.Todo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Todo, len(r.todos))
	copy(result, r.todos)
	return result
}

func (r *inMemoryTodoRepo) FindByID(id int) (model.Todo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, t := range r.todos {
		if t.ID == id {
			return t, true
		}
	}
	return model.Todo{}, false
}

func (r *inMemoryTodoRepo) Create(todo model.Todo) model.Todo {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counter++
	todo.ID = r.counter
	r.todos = append(r.todos, todo)
	return todo
}

func (r *inMemoryTodoRepo) Update(todo model.Todo) (model.Todo, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, t := range r.todos {
		if t.ID == todo.ID {
			r.todos[i] = todo
			return todo, true
		}
	}
	return model.Todo{}, false
}

func (r *inMemoryTodoRepo) Delete(id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, t := range r.todos {
		if t.ID == id {
			r.todos = append(r.todos[:i], r.todos[i+1:]...)
			return true
		}
	}
	return false
}
