package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"golang-practice/internal/models"
	"golang-practice/internal/services"
)

// TaskHandler handles HTTP requests for tasks
type TaskHandler struct {
	service *services.TaskService
}

// NewTaskHandler creates a new task handler
func NewTaskHandler(service *services.TaskService) *TaskHandler {
	return &TaskHandler{
		service: service,
	}
}

// StartServer starts the HTTP server
func (h *TaskHandler) StartServer(port int) {
	mux := http.NewServeMux()
	
	// Register routes
	mux.HandleFunc("/tasks", h.handleTasks)
	mux.HandleFunc("/tasks/", h.handleTaskByID)
	mux.HandleFunc("/health", h.handleHealth)
	
	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Server listening on http://localhost%s\n", addr)
	fmt.Println("Endpoints:")
	fmt.Println("  GET    /tasks      - List all tasks")
	fmt.Println("  POST   /tasks      - Create a task")
	fmt.Println("  GET    /tasks/{id} - Get a task")
	fmt.Println("  PUT    /tasks/{id} - Update a task")
	fmt.Println("  DELETE /tasks/{id} - Delete a task")
	fmt.Println("  GET    /health     - Health check")
	
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// handleTasks handles /tasks endpoint
func (h *TaskHandler) handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listTasks(w, r)
	case http.MethodPost:
		h.createTask(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleTaskByID handles /tasks/{id} endpoint
func (h *TaskHandler) handleTaskByID(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path
	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id := strings.Split(path, "/")[0]
	
	if id == "" {
		http.Error(w, "Task ID required", http.StatusBadRequest)
		return
	}
	
	switch r.Method {
	case http.MethodGet:
		h.getTask(w, r, id)
	case http.MethodPut:
		h.updateTask(w, r, id)
	case http.MethodDelete:
		h.deleteTask(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// listTasks returns all tasks
func (h *TaskHandler) listTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.service.GetAllTasks()
	h.writeJSON(w, http.StatusOK, tasks)
}

// createTask creates a new task
func (h *TaskHandler) createTask(w http.ResponseWriter, r *http.Request) {
	var task models.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	newTask := models.NewTask(task.Title, task.Description, task.Priority)
	if err := h.service.AddTask(newTask); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	h.writeJSON(w, http.StatusCreated, newTask)
}

// getTask returns a specific task
func (h *TaskHandler) getTask(w http.ResponseWriter, r *http.Request, id string) {
	task, err := h.service.GetTask(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	
	h.writeJSON(w, http.StatusOK, task)
}

// updateTask updates a task
func (h *TaskHandler) updateTask(w http.ResponseWriter, r *http.Request, id string) {
	var task models.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	existingTask, err := h.service.GetTask(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	
	// Update fields
	if task.Title != "" {
		existingTask.Title = task.Title
	}
	if task.Description != "" {
		existingTask.Description = task.Description
	}
	if task.Status != "" {
		existingTask.Status = task.Status
	}
	if task.Priority != "" {
		existingTask.Priority = task.Priority
	}
	
	h.writeJSON(w, http.StatusOK, existingTask)
}

// deleteTask deletes a task
func (h *TaskHandler) deleteTask(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.service.DeleteTask(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

// handleHealth returns health status
func (h *TaskHandler) handleHealth(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

// writeJSON writes JSON response
func (h *TaskHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON: %v", err)
	}
}

