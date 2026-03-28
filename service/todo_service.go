package service

import (
	"errors"
	"strings"
	"time"

	"github.com/fastwork/htmx-todo/model"
	"github.com/fastwork/htmx-todo/repository"
)

var (
	ErrNotFound   = errors.New("todo not found")
	ErrEmptyTitle = errors.New("title cannot be empty")
)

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
	return s.repo.FindAll()
}

func (s *todoService) GetByID(id int) (model.Todo, error) {
	todo, ok := s.repo.FindByID(id)
	if !ok {
		return model.Todo{}, ErrNotFound
	}
	return todo, nil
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
	return s.repo.Create(todo), nil
}

func (s *todoService) Update(id int, title string, done bool) (model.Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Todo{}, ErrEmptyTitle
	}
	todo, ok := s.repo.FindByID(id)
	if !ok {
		return model.Todo{}, ErrNotFound
	}
	todo.Title = title
	todo.Done = done
	todo.UpdatedAt = time.Now()
	updated, _ := s.repo.Update(todo)
	return updated, nil
}

func (s *todoService) ToggleDone(id int) (model.Todo, error) {
	todo, ok := s.repo.FindByID(id)
	if !ok {
		return model.Todo{}, ErrNotFound
	}
	todo.Done = !todo.Done
	todo.UpdatedAt = time.Now()
	updated, _ := s.repo.Update(todo)
	return updated, nil
}

func (s *todoService) Delete(id int) error {
	if _, ok := s.repo.FindByID(id); !ok {
		return ErrNotFound
	}
	s.repo.Delete(id)
	return nil
}
