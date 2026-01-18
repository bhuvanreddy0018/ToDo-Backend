package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"todo-backend/internal/handlers"
	"todo-backend/internal/models"
	"todo-backend/internal/services"
)

func setupTaskRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// MockTaskService is a mock implementation of TaskService
type MockTaskService struct {
	mock.Mock
}

func (m *MockTaskService) CreateTask(task *models.Task) error {
	args := m.Called(task)
	return args.Error(0)
}

func (m *MockTaskService) GetTask(id int) (*models.Task, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Task), args.Error(1)
}

func (m *MockTaskService) UpdateTask(taskID, ownerID int, updates *models.Task) error {
	args := m.Called(taskID, ownerID, updates)
	return args.Error(0)
}

func (m *MockTaskService) DeleteTask(taskID, ownerID int) error {
	args := m.Called(taskID, ownerID)
	return args.Error(0)
}

func TestTaskHandler_CreateTask(t *testing.T) {
	mockService := new(MockTaskService)
	handler := handlers.NewTaskHandler(mockService)

	router := setupTaskRouter()
	router.POST("/api/tasks", func(c *gin.Context) {
		c.Set("user_id", 1)
		handler.CreateTask(c)
	})

	taskReq := struct {
		Description string `json:"description"`
	}{
		Description: "Test task",
	}

	body, _ := json.Marshal(taskReq)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mockService.On("CreateTask", mock.AnythingOfType("*models.Task")).Return(nil).Run(func(args mock.Arguments) {
		task := args.Get(0).(*models.Task)
		task.ID = 1
	})

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}

func TestTaskHandler_GetTask(t *testing.T) {
	mockService := new(MockTaskService)
	handler := handlers.NewTaskHandler(mockService)

	router := setupTaskRouter()
	router.GET("/api/tasks/:id", handler.GetTask)

	expectedTask := &models.Task{
		ID:          1,
		Description: "Test task",
		OwnerID:     1,
		IsCompleted: false,
	}

	mockService.On("GetTask", 1).Return(expectedTask, nil)

	req, _ := http.NewRequest("GET", "/api/tasks/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestTaskHandler_GetTask_NotFound(t *testing.T) {
	mockService := new(MockTaskService)
	handler := handlers.NewTaskHandler(mockService)

	router := setupTaskRouter()
	router.GET("/api/tasks/:id", handler.GetTask)

	mockService.On("GetTask", 999).Return(nil, services.ErrTaskNotFound)

	req, _ := http.NewRequest("GET", "/api/tasks/999", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	mockService.AssertExpectations(t)
}

func TestTaskHandler_UpdateTask(t *testing.T) {
	mockService := new(MockTaskService)
	handler := handlers.NewTaskHandler(mockService)

	router := setupTaskRouter()
	router.PUT("/api/tasks/:id", func(c *gin.Context) {
		c.Set("user_id", 1)
		handler.UpdateTask(c)
	})

	updateReq := struct {
		Description string `json:"description"`
		IsCompleted bool   `json:"is_completed"`
	}{
		Description: "Updated task",
		IsCompleted: true,
	}

	body, _ := json.Marshal(updateReq)
	req, _ := http.NewRequest("PUT", "/api/tasks/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	updatedTask := &models.Task{
		ID:          1,
		Description: "Updated task",
		IsCompleted: true,
	}

	mockService.On("UpdateTask", 1, 1, mock.AnythingOfType("*models.Task")).Return(nil)
	mockService.On("GetTask", 1).Return(updatedTask, nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestTaskHandler_UpdateTask_Unauthorized(t *testing.T) {
	mockService := new(MockTaskService)
	handler := handlers.NewTaskHandler(mockService)

	router := setupTaskRouter()
	router.PUT("/api/tasks/:id", func(c *gin.Context) {
		c.Set("user_id", 2) // Different user
		handler.UpdateTask(c)
	})

	updateReq := struct {
		Description string `json:"description"`
		IsCompleted bool   `json:"is_completed"`
	}{
		Description: "Updated task",
	}

	body, _ := json.Marshal(updateReq)
	req, _ := http.NewRequest("PUT", "/api/tasks/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mockService.On("UpdateTask", 1, 2, mock.AnythingOfType("*models.Task")).Return(services.ErrUnauthorized)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	mockService.AssertExpectations(t)
}

func TestTaskHandler_DeleteTask(t *testing.T) {
	mockService := new(MockTaskService)
	handler := handlers.NewTaskHandler(mockService)

	router := setupTaskRouter()
	router.DELETE("/api/tasks/:id", func(c *gin.Context) {
		c.Set("user_id", 1)
		handler.DeleteTask(c)
	})

	req, _ := http.NewRequest("DELETE", "/api/tasks/1", nil)
	w := httptest.NewRecorder()

	mockService.On("DeleteTask", 1, 1).Return(nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestTaskHandler_DeleteTask_Unauthorized(t *testing.T) {
	mockService := new(MockTaskService)
	handler := handlers.NewTaskHandler(mockService)

	router := setupTaskRouter()
	router.DELETE("/api/tasks/:id", func(c *gin.Context) {
		c.Set("user_id", 2) // Different user
		handler.DeleteTask(c)
	})

	req, _ := http.NewRequest("DELETE", "/api/tasks/1", nil)
	w := httptest.NewRecorder()

	mockService.On("DeleteTask", 1, 2).Return(services.ErrUnauthorized)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	mockService.AssertExpectations(t)
}
