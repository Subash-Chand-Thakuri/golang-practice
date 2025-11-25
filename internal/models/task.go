package models

import (
	"fmt"
	"time"
)

// Task represents a task in the system
type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // "pending", "in_progress", "completed"
	Priority    string    `json:"priority"` // "low", "medium", "high"
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewTask creates a new task with default values
func NewTask(title, description, priority string) *Task {
	now := time.Now()
	return &Task{
		ID:          generateID(),
		Title:       title,
		Description: description,
		Status:      "pending",
		Priority:    priority,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// String implements the Stringer interface
func (t *Task) String() string {
	return fmt.Sprintf("Task{ID: %s, Title: %s, Status: %s, Priority: %s}",
		t.ID, t.Title, t.Status, t.Priority)
}

// Complete marks the task as completed
func (t *Task) Complete() {
	t.Status = "completed"
	t.UpdatedAt = time.Now()
}

// Start marks the task as in progress
func (t *Task) Start() {
	t.Status = "in_progress"
	t.UpdatedAt = time.Now()
}

// generateID generates a simple ID (in production, use UUID)
func generateID() string {
	return fmt.Sprintf("task-%d", time.Now().UnixNano())
}

