package repository

import (
	"errors"
	"sync"

	"github.com/w-tianshui/task-api/internal/model"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository interface {
	List() []model.Task
	Create(task model.Task) model.Task
	MarkDone(id int64) (model.Task, error)
}

type MemoryTaskRepository struct {
	mu     sync.RWMutex
	nextID int64
	tasks  []model.Task
}

func NewMemoryTaskRepository() *MemoryTaskRepository {
	return &MemoryTaskRepository{
		nextID: 1,
		tasks:  make([]model.Task, 0),
	}
}

func (r *MemoryTaskRepository) List() []model.Task {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tasks := make([]model.Task, len(r.tasks))
	copy(tasks, r.tasks)
	return tasks
}

func (r *MemoryTaskRepository) Create(task model.Task) model.Task {
	r.mu.Lock()
	defer r.mu.Unlock()

	task.ID = r.nextID
	r.nextID++
	r.tasks = append(r.tasks, task)
	return task
}

func (r *MemoryTaskRepository) MarkDone(id int64) (model.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.tasks {
		if r.tasks[i].ID == id {
			r.tasks[i].Done = true
			return r.tasks[i], nil
		}
	}

	return model.Task{}, ErrTaskNotFound
}
