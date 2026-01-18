package services

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"todo-backend/internal/models"
	"todo-backend/internal/services"
)

// MockTaskRepository is a mock implementation of TaskRepository
type MockTaskRepository struct {
	mock.Mock
}

func (m *MockTaskRepository) Create(task *models.Task) error {
	args := m.Called(task)
	return args.Error(0)
}

func (m *MockTaskRepository) GetByID(id int) (*models.Task, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Task), args.Error(1)
}

func (m *MockTaskRepository) Update(task *models.Task) error {
	args := m.Called(task)
	return args.Error(0)
}

func (m *MockTaskRepository) Delete(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestTaskService_CreateTask(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	task := &models.Task{
		Description: "Test task",
		OwnerID:     1,
		IsCompleted: false,
	}

	mockRepo.On("Create", task).Return(nil)

	err := service.CreateTask(task)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestTaskService_CreateTask_EmptyDescription(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	task := &models.Task{
		Description: "",
		OwnerID:     1,
	}

	err := service.CreateTask(task)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "description cannot be empty")
	mockRepo.AssertNotCalled(t, "Create")
}

func TestTaskService_GetTask(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	expectedTask := &models.Task{
		ID:          1,
		Description: "Test task",
		OwnerID:     1,
		IsCompleted: false,
	}

	mockRepo.On("GetByID", 1).Return(expectedTask, nil)

	task, err := service.GetTask(1)
	assert.NoError(t, err)
	assert.Equal(t, expectedTask.ID, task.ID)
	mockRepo.AssertExpectations(t)
}

func TestTaskService_GetTask_NotFound(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	mockRepo.On("GetByID", 999).Return(nil, sql.ErrNoRows)

	task, err := service.GetTask(999)
	assert.Error(t, err)
	assert.Nil(t, task)
	assert.Equal(t, ErrTaskNotFound, err)
	mockRepo.AssertExpectations(t)
}

func TestTaskService_UpdateTask(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	existingTask := &models.Task{
		ID:          1,
		Description: "Old description",
		OwnerID:     1,
		IsCompleted: false,
	}

	updates := &models.Task{
		Description: "New description",
		IsCompleted: true,
	}

	mockRepo.On("GetByID", 1).Return(existingTask, nil)
	mockRepo.On("Update", mock.AnythingOfType("*models.Task")).Return(nil)

	err := service.UpdateTask(1, 1, updates)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestTaskService_UpdateTask_Unauthorized(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	existingTask := &models.Task{
		ID:          1,
		Description: "Test task",
		OwnerID:     1, // Owner is user 1
	}

	updates := &models.Task{
		Description: "New description",
	}

	mockRepo.On("GetByID", 1).Return(existingTask, nil)

	err := service.UpdateTask(1, 2, updates) // User 2 trying to update user 1's task
	assert.Error(t, err)
	assert.Equal(t, ErrUnauthorized, err)
	mockRepo.AssertNotCalled(t, "Update")
}

func TestTaskService_DeleteTask(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	existingTask := &models.Task{
		ID:      1,
		OwnerID: 1,
	}

	mockRepo.On("GetByID", 1).Return(existingTask, nil)
	mockRepo.On("Delete", 1).Return(nil)

	err := service.DeleteTask(1, 1)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestTaskService_DeleteTask_Unauthorized(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	existingTask := &models.Task{
		ID:      1,
		OwnerID: 1, // Owner is user 1
	}

	mockRepo.On("GetByID", 1).Return(existingTask, nil)

	err := service.DeleteTask(1, 2) // User 2 trying to delete user 1's task
	assert.Error(t, err)
	assert.Equal(t, ErrUnauthorized, err)
	mockRepo.AssertNotCalled(t, "Delete")
}
