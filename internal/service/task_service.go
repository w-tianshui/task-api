package service

import (
	"errors"
	"strings"

	"github.com/w-tianshui/task-api/internal/model"
	"github.com/w-tianshui/task-api/internal/repository"
)

var ErrInvalidTitle = errors.New("title is required")

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) ListTasks() []model.Task {
	return s.repo.List()
}

func (s *TaskService) CreateTask(req model.CreateTaskRequest) (model.Task, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return model.Task{}, ErrInvalidTitle
	}

	task := model.Task{
		Title:       title,
		Description: strings.TrimSpace(req.Description),
		Done:        false,
	}

	return s.repo.Create(task), nil
}

func (s *TaskService) FinishTask(id int64) (model.Task, error) {
	return s.repo.MarkDone(id)
}
