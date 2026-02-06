package service

import (
	"github.com/user/todo-app/internal/model"
	"github.com/user/todo-app/internal/repository"
)

type Service struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) AddTodo(title string) (*model.Todo, error) {
	todo := &model.Todo{
		Title:     title,
		Completed: false,
	}
	return s.repo.Create(todo)
}

func (s *Service) GetAllTodos() ([]model.Todo, error) {
	return s.repo.List()
}

func (s *Service) GetTodo(id int) (*model.Todo, error) {
	return s.repo.GetByID(id)
}

func (s *Service) ToggleTodo(id int) (*model.Todo, error) {
	todo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	todo.Completed = !todo.Completed
	return s.repo.Update(todo)
}

func (s *Service) RemoveTodo(id int) error {
	return s.repo.Delete(id)
}
