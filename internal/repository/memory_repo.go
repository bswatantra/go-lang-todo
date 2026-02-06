package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/user/todo-app/internal/model"
)

var ErrTodoNotFound = errors.New("todo not found")

type Repository interface {
	Create(todo *model.Todo) (*model.Todo, error)
	List() ([]model.Todo, error)
	GetByID(id int) (*model.Todo, error)
	Update(todo *model.Todo) (*model.Todo, error)
	Delete(id int) error
}

type MemoryRepository struct {
	mu    sync.RWMutex
	todos map[int]model.Todo
	nextID int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		todos:  make(map[int]model.Todo),
		nextID: 1,
	}
}

func (r *MemoryRepository) Create(todo *model.Todo) (*model.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	todo.ID = r.nextID
	todo.CreatedAt = time.Now()
	r.todos[todo.ID] = *todo
	r.nextID++

	return todo, nil
}

func (r *MemoryRepository) List() ([]model.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todos := make([]model.Todo, 0, len(r.todos))
	for _, t := range r.todos {
		todos = append(todos, t)
	}
	return todos, nil
}

func (r *MemoryRepository) GetByID(id int) (*model.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todo, ok := r.todos[id]
	if !ok {
		return nil, ErrTodoNotFound
	}
	return &todo, nil
}

func (r *MemoryRepository) Update(todo *model.Todo) (*model.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.todos[todo.ID]; !ok {
		return nil, ErrTodoNotFound
	}

	r.todos[todo.ID] = *todo
	return todo, nil
}

func (r *MemoryRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.todos[id]; !ok {
		return ErrTodoNotFound
	}

	delete(r.todos, id)
	return nil
}
