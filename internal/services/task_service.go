package services

import (
	"database/sql"
	"errors"

	"todo-backend/internal/models"
	"todo-backend/internal/repository"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrUnauthorized = errors.New("unauthorized: only task owner can perform this action")
)

// TaskService handles task business logic
type TaskService struct {
	taskRepo *repository.TaskRepository
}

// NewTaskService creates a new task service
func NewTaskService(taskRepo *repository.TaskRepository) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
	}
}

// CreateTask creates a new task
func (s *TaskService) CreateTask(task *models.Task) error {
	if task.Description == "" {
		return errors.New("task description cannot be empty")
	}
	return s.taskRepo.Create(task)
}

// GetTask retrieves a task by ID
func (s *TaskService) GetTask(id int) (*models.Task, error) {
	task, err := s.taskRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return task, nil
}

// UpdateTask updates an existing task (with owner verification)
func (s *TaskService) UpdateTask(taskID, ownerID int, updates *models.Task) error {
	// Get existing task
	task, err := s.taskRepo.GetByID(taskID)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrTaskNotFound
		}
		return err
	}

	// Verify ownership
	if task.OwnerID != ownerID {
		return ErrUnauthorized
	}

	// Update task fields
	task.Description = updates.Description
	task.IsCompleted = updates.IsCompleted
	task.ID = taskID

	return s.taskRepo.Update(task)
}

// DeleteTask deletes a task (with owner verification)
func (s *TaskService) DeleteTask(taskID, ownerID int) error {
	// Get existing task to verify ownership
	task, err := s.taskRepo.GetByID(taskID)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrTaskNotFound
		}
		return err
	}

	// Verify ownership
	if task.OwnerID != ownerID {
		return ErrUnauthorized
	}

	return s.taskRepo.Delete(taskID)
}
