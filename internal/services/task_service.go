package services

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"golang-practice/internal/models"
)

// TaskService handles task business logic
type TaskService struct {
	tasks  map[string]*models.Task
	mutex  sync.RWMutex // For thread-safe operations
	dataFile string
}

// NewTaskService creates a new task service
func NewTaskService(dataFile string) *TaskService {
	service := &TaskService{
		tasks:    make(map[string]*models.Task),
		dataFile: dataFile,
	}
	
	// Load existing tasks from file
	service.LoadFromFile()
	
	return service
}

// AddTask adds a new task
func (s *TaskService) AddTask(task *models.Task) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	s.tasks[task.ID] = task
	return nil
}

// GetTask retrieves a task by ID
func (s *TaskService) GetTask(id string) (*models.Task, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	task, exists := s.tasks[id]
	if !exists {
		return nil, fmt.Errorf("task not found: %s", id)
	}
	
	return task, nil
}

// GetAllTasks returns all tasks
func (s *TaskService) GetAllTasks() []*models.Task {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	tasks := make([]*models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	
	return tasks
}

// CompleteTask marks a task as completed
func (s *TaskService) CompleteTask(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	task, exists := s.tasks[id]
	if !exists {
		return fmt.Errorf("task not found: %s", id)
	}
	
	task.Complete()
	return nil
}

// DeleteTask removes a task
func (s *TaskService) DeleteTask(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if _, exists := s.tasks[id]; !exists {
		return fmt.Errorf("task not found: %s", id)
	}
	
	delete(s.tasks, id)
	return nil
}

// SaveToFile saves tasks to JSON file
func (s *TaskService) SaveToFile() error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	tasks := make([]*models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %w", err)
	}
	
	if err := os.WriteFile(s.dataFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	
	return nil
}

// LoadFromFile loads tasks from JSON file
func (s *TaskService) LoadFromFile() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	data, err := os.ReadFile(s.dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist yet, that's okay
			return nil
		}
		return fmt.Errorf("failed to read file: %w", err)
	}
	
	var tasks []*models.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return fmt.Errorf("failed to unmarshal tasks: %w", err)
	}
	
	s.tasks = make(map[string]*models.Task)
	for _, task := range tasks {
		s.tasks[task.ID] = task
	}
	
	return nil
}

