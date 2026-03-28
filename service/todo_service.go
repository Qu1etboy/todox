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
	GetAll() []model.Todo
	GetByID(id int) (model.Todo, error)
	Create(title string) (model.Todo, error)
	Update(id int, title string, done bool) (model.Todo, error)
	ToggleDone(id int) (model.Todo, error)
	Delete(id int) error
}

type todoService struct {
	repo repository.TodoRepository
}

func NewTodoService(repo repository.TodoRepository) TodoService {
	return &todoService{repo: repo}
}

func (s *todoService) GetAll() []model.Todo {
	todos, _ := s.repo.FindAll(context.Background())
	return todos
}

func (s *todoService) GetByID(id int) (model.Todo, error) {
	return s.repo.FindByID(context.Background(), id)
}

func (s *todoService) Create(title string) (model.Todo, error) {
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
	return s.repo.Create(context.Background(), todo)
}

func (s *todoService) Update(id int, title string, done bool) (model.Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Todo{}, ErrEmptyTitle
	}
	todo, err := s.repo.FindByID(context.Background(), id)
	if err != nil {
		return model.Todo{}, err
	}
	todo.Title = title
	todo.Done = done
	todo.UpdatedAt = time.Now()
	return s.repo.Update(context.Background(), todo)
}

func (s *todoService) ToggleDone(id int) (model.Todo, error) {
	todo, err := s.repo.FindByID(context.Background(), id)
	if err != nil {
		return model.Todo{}, err
	}
	todo.Done = !todo.Done
	todo.UpdatedAt = time.Now()
	return s.repo.Update(context.Background(), todo)
}

func (s *todoService) Delete(id int) error {
	return s.repo.Delete(context.Background(), id)
}
