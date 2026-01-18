package repository_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"todo-backend/internal/models"
	"todo-backend/internal/repository"
)

func TestTaskRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := repository.NewTaskRepository(db)

	task := &models.Task{
		Description: "Test task",
		OwnerID:     1,
		IsCompleted: false,
	}

	mock.ExpectQuery(`INSERT INTO tasks`).
		WithArgs(task.Description, task.OwnerID, task.IsCompleted, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	err = repo.Create(task)
	assert.NoError(t, err)
	assert.Equal(t, 1, task.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_GetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := repository.NewTaskRepository(db)

	expectedTask := &models.Task{
		ID:          1,
		Description: "Test task",
		OwnerID:     1,
		IsCompleted: false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mock.ExpectQuery(`SELECT`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "description", "owner_id", "is_completed", "created_at", "updated_at"}).
			AddRow(expectedTask.ID, expectedTask.Description, expectedTask.OwnerID,
				expectedTask.IsCompleted, expectedTask.CreatedAt, expectedTask.UpdatedAt))

	task, err := repo.GetByID(1)
	assert.NoError(t, err)
	assert.Equal(t, expectedTask.ID, task.ID)
	assert.Equal(t, expectedTask.Description, task.Description)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_GetByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := repository.NewTaskRepository(db)

	mock.ExpectQuery(`SELECT`).
		WithArgs(999).
		WillReturnError(sql.ErrNoRows)

	task, err := repo.GetByID(999)
	assert.Error(t, err)
	assert.Nil(t, task)
	assert.Equal(t, sql.ErrNoRows, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := repository.NewTaskRepository(db)

	task := &models.Task{
		ID:          1,
		Description: "Updated task",
		IsCompleted: true,
	}

	mock.ExpectExec(`UPDATE tasks`).
		WithArgs(task.Description, task.IsCompleted, sqlmock.AnyArg(), task.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Update(task)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_Delete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := repository.NewTaskRepository(db)

	mock.ExpectExec(`DELETE FROM tasks`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Delete(1)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
