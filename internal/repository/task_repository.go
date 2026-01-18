package repository

import (
	"database/sql"
	"time"

	"todo-backend/internal/models"
)

// TaskRepository handles task data operations
type TaskRepository struct {
	db *sql.DB
}

// NewTaskRepository creates a new task repository
func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// Create inserts a new task into the database
func (r *TaskRepository) Create(task *models.Task) error {
	query := `
		INSERT INTO tasks (description, owner_id, is_completed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	now := time.Now()
	err := r.db.QueryRow(
		query,
		task.Description,
		task.OwnerID,
		task.IsCompleted,
		now,
		now,
	).Scan(&task.ID)

	if err != nil {
		return err
	}

	task.CreatedAt = now
	task.UpdatedAt = now
	return nil
}

// GetByID retrieves a task by its ID
func (r *TaskRepository) GetByID(id int) (*models.Task, error) {
	query := `
		SELECT id, description, owner_id, is_completed, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`
	task := &models.Task{}
	err := r.db.QueryRow(query, id).Scan(
		&task.ID,
		&task.Description,
		&task.OwnerID,
		&task.IsCompleted,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return task, nil
}

// Update updates an existing task
func (r *TaskRepository) Update(task *models.Task) error {
	query := `
		UPDATE tasks
		SET description = $1, is_completed = $2, updated_at = $3
		WHERE id = $4
	`
	now := time.Now()
	_, err := r.db.Exec(
		query,
		task.Description,
		task.IsCompleted,
		now,
		task.ID,
	)

	if err != nil {
		return err
	}

	task.UpdatedAt = now
	return nil
}

// Delete removes a task from the database
func (r *TaskRepository) Delete(id int) error {
	query := `DELETE FROM tasks WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
