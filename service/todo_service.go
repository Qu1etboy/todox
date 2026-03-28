package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/fastwork/htmx-todo/model"
	"github.com/fastwork/htmx-todo/repository"
)

var ErrEmptyTitle = errors.New("title cannot be empty")

// ErrNotFound is re-exported so callers don't need to import the repository package.
var ErrNotFound = repository.ErrNotFound

type TodoService interface {
	GetAll(ctx context.Context) ([]model.Todo, error)
	GetByID(ctx context.Context, id int) (model.Todo, error)
	Create(ctx context.Context, title string) (model.Todo, error)
	Update(ctx context.Context, id int, title string, done bool) (model.Todo, error)
	ToggleDone(ctx context.Context, id int) (model.Todo, error)
	Delete(ctx context.Context, id int) error
}

type todoService struct {
	repo repository.TodoRepository
}

func NewTodoService(repo repository.TodoRepository) TodoService {
	return &todoService{repo: repo}
}

func (s *todoService) GetAll(ctx context.Context) ([]model.Todo, error) {
	return s.repo.FindAll(ctx)
}

func (s *todoService) GetByID(ctx context.Context, id int) (model.Todo, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *todoService) Create(ctx context.Context, title string) (model.Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Todo{}, ErrEmptyTitle
	}
	now := time.Now()
	todo := model.Todo{
		Title:     title,
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return s.repo.Create(ctx, todo)
}

func (s *todoService) Update(ctx context.Context, id int, title string, done bool) (model.Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Todo{}, ErrEmptyTitle
	}
	todo, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return model.Todo{}, err
	}
	todo.Title = title
	todo.Done = done
	todo.UpdatedAt = time.Now()
	return s.repo.Update(ctx, todo)
}

func (s *todoService) ToggleDone(ctx context.Context, id int) (model.Todo, error) {
	todo, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return model.Todo{}, err
	}
	todo.Done = !todo.Done
	todo.UpdatedAt = time.Now()
	return s.repo.Update(ctx, todo)
}

func (s *todoService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
