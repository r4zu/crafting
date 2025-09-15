package repository_test

import (
	"testing"
	"time"

	"go-todo-api/models"
	"go-todo-api/repository"
)

func TestInMemoryTaskRepository(t *testing.T) {
	repo := repository.NewInMemoryTaskRepository()

	// --- Test CreateTask ---
	t.Run("CreateTask should add a new task", func(t *testing.T) {
		task := models.Task{
			ID:          "1",
			Title:       "Test Task 1",
			Description: "Description for Test Task 1",
			Completed:   false,
			CreatedAt:   time.Now(),
		}
		err := repo.CreateTask(task)
		if err != nil {
			t.Fatalf("CreateTask failed: %v", err)
		}

		foundTask, err := repo.GetTaskByID("1")
		if err != nil {
			t.Fatalf("GetTaskById failed after create: %v", err)
		}
		if foundTask.ID != task.ID || foundTask.Title != task.Title {
			t.Errorf("Created task mismatch. Expected %+v, Got %+v", task, *foundTask)
		}
	})

	t.Run("CreateTask should fail if ID already exists", func(t *testing.T) {
		task := models.Task{
			ID:          "1",
			Title:       "Another Task",
			Description: "This should fail",
			Completed:   false,
			CreatedAt:   time.Now(),
		}
		err := repo.CreateTask(task)
		if err == nil {
			t.Fatal("CreateTask did not fail for duplicate ID")
		}
		expectedError := "la tarea con ID 1 ya existe"
		if err.Error() != expectedError {
			t.Errorf("Expected error %q, Got %q", expectedError, err.Error())
		}
	})

	// --- Test GetAllTasks ---
	t.Run("GetAllTasks should return all tasks", func(t *testing.T) {
		task2 := models.Task{
			ID:          "2",
			Title:       "Test Task 2",
			Description: "Description for Test Task 2",
			Completed:   false,
			CreatedAt:   time.Now(),
		}
		err := repo.CreateTask(task2)
		if err != nil {
			t.Fatalf("CreateTask failed for second task: %v", err)
		}

		tasks, err := repo.GetAllTasks()
		if err != nil {
			t.Fatalf("GetAllTasks failed: %v", err)
		}
		if len(tasks) != 2 {
			t.Errorf("Expected 2 task, Got %d", len(tasks))
		}
	})

	// --- Test GetTaskByID ---
	t.Run("GetTaskByID should return task if found", func(t *testing.T) {
		task, err := repo.GetTaskByID("1")
		if err != nil {
			t.Fatalf("GetTaskByID failed: %v", err)
		}
		if task.ID != "1" {
			t.Errorf("Expected task ID 1, Got %s", task.ID)
		}
	})

	t.Run("GetTaskByID should return error if not found", func(t *testing.T) {
		_, err := repo.GetTaskByID("non-existent-id")
		if err == nil {
			t.Fatal("GetTaskByID did not return error for non-existent ID")
		}
		expectedError := "tarea con ID non-existent-id no encontrada"
		if err.Error() != expectedError {
			t.Errorf("Expected error %q, Got %q", expectedError, err.Error())
		}
	})

	// --- Test UpdateTask ---
	t.Run("UpdateTask should update an existing task", func(t *testing.T) {
		updatedTask := models.Task{
			ID:          "1",
			Title:       "Updated Task 1",
			Description: "Updated description",
			Completed:   true,
			CreatedAt:   time.Now().Add(-1 * time.Hour), // Simulate a past creation time
		}
		err := repo.UpdateTask(updatedTask)
		if err != nil {
			t.Fatalf("UpdateTask failed: %v", err)
		}

		foundTask, err := repo.GetTaskByID("1")
		if err != nil {
			t.Fatalf("GetTaskByID failed after update: %v", err)
		}
		if foundTask.Title != updatedTask.Title || foundTask.Completed != updatedTask.Completed {
			t.Errorf("Task not updated correctly. Expected %+v, Got %+v", updatedTask, *foundTask)
		}
	})

	t.Run("UpdateTask should return error if task not found", func(t *testing.T) {
		nonExistentTask := models.Task{
			ID:    "non-existent-id",
			Title: "Should not update",
		}
		err := repo.UpdateTask(nonExistentTask)
		if err == nil {
			t.Fatal("UpdateTask did not return error for non-existent task")
		}
		expectedError := "tarea con ID non-existent-id no encontrada para actualizar"
		if err.Error() != expectedError {
			t.Errorf("Expected error %q, Got %q", expectedError, err.Error())
		}
	})

	// --- Test DeleteTask ---
	t.Run("DeleteTask should remove an existing task", func(t *testing.T) {
		err := repo.DeleteTask("1")
		if err != nil {
			t.Fatalf("DeleteTask failed: %v", err)
		}

		_, err = repo.GetTaskByID("1")
		if err == nil {
			t.Fatal("Task 1 was not deleted")
		}
		expectedError := "tarea con ID 1 no encontrada"
		if err.Error() != expectedError {
			t.Errorf("Expected error %q, Got %q", expectedError, err.Error())
		}

		err = repo.DeleteTask("non-existent-id")
		if err == nil {
			t.Fatal("DeleteTask did not return error for non-existent ID")
		}
		expectedError = "tarea con ID non-existent-id no encontrada para eliminar"
		if err.Error() != expectedError {
			t.Errorf("Expected error %q, Got %q", expectedError, err.Error())
		}
	})
}
