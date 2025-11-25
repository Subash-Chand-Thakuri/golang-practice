package services

import (
	"os"
	"testing"

	"golang-practice/internal/models"
)

func TestTaskService(t *testing.T) {
	// Use a test file
	testFile := "test_tasks.json"
	defer os.Remove(testFile) // Clean up after test
	
	service := NewTaskService(testFile)
	
	// Test AddTask
	task := models.NewTask("Test Task", "This is a test", "high")
	if err := service.AddTask(task); err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}
	
	// Test GetTask
	retrieved, err := service.GetTask(task.ID)
	if err != nil {
		t.Fatalf("Failed to get task: %v", err)
	}
	if retrieved.Title != task.Title {
		t.Errorf("Expected title %s, got %s", task.Title, retrieved.Title)
	}
	
	// Test GetAllTasks
	tasks := service.GetAllTasks()
	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}
	
	// Test CompleteTask
	if err := service.CompleteTask(task.ID); err != nil {
		t.Fatalf("Failed to complete task: %v", err)
	}
	
	retrieved, _ = service.GetTask(task.ID)
	if retrieved.Status != "completed" {
		t.Errorf("Expected status 'completed', got %s", retrieved.Status)
	}
	
	// Test DeleteTask
	if err := service.DeleteTask(task.ID); err != nil {
		t.Fatalf("Failed to delete task: %v", err)
	}
	
	_, err = service.GetTask(task.ID)
	if err == nil {
		t.Error("Expected error when getting deleted task")
	}
	
	// Test SaveToFile and LoadFromFile
	task2 := models.NewTask("Task 2", "Description", "medium")
	service.AddTask(task2)
	
	if err := service.SaveToFile(); err != nil {
		t.Fatalf("Failed to save: %v", err)
	}
	
	// Create new service to test loading
	service2 := NewTaskService(testFile)
	tasks = service2.GetAllTasks()
	if len(tasks) != 1 {
		t.Errorf("Expected 1 task after load, got %d", len(tasks))
	}
}

