package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// Task is similar to a Java class with fields and getters/setters.
// The tags `json:"id"` tell Go how to map JSON fields <-> struct fields.
type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// ===== In-memory storage (like a static Map in Java) =====

var (
	tasks      = make(map[string]*Task) // Map<String, Task>
	tasksMutex sync.RWMutex             // like "synchronized" / ReentrantReadWriteLock
	nextID     = 1                      // simple auto-increment ID
)

// main is like public static void main(String[] args) in Java.
func main() {
	// /api/tasks -> create or list
	http.HandleFunc("/api/tasks", tasksHandler)
	// /api/tasks/{id} -> get, update, delete
	http.HandleFunc("/api/tasks/", taskByIDHandler)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

// ===== Routing layer (similar to @RequestMapping methods) =====

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		createTask(w, r) // POST /api/tasks
	case http.MethodGet:
		listTasks(w, r) // GET /api/tasks
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func taskByIDHandler(w http.ResponseWriter, r *http.Request) {
	// r.URL.Path is like HttpServletRequest.getRequestURI()
	// We remove the prefix "/api/tasks/" and get {id}
	id := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getTaskByID(w, r, id) // GET /api/tasks/{id}
	case http.MethodPut:
		updateTask(w, r, id) // PUT /api/tasks/{id}
	case http.MethodDelete:
		deleteTask(w, r, id) // DELETE /api/tasks/{id}
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// ===== Handlers (similar to controller methods in Spring) =====

func createTask(w http.ResponseWriter, r *http.Request) {
	var input Task
	// Like ObjectMapper.readValue(request.getInputStream(), Task.class)
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	tasksMutex.Lock()
	defer tasksMutex.Unlock()

	id := strconv.Itoa(nextID)
	nextID++

	task := &Task{
		ID:          id,
		Title:       input.Title,
		Description: input.Description,
		Completed:   input.Completed,
	}
	tasks[id] = task

	writeJSON(w, http.StatusCreated, task)
}

func listTasks(w http.ResponseWriter, r *http.Request) {
	tasksMutex.RLock()
	defer tasksMutex.RUnlock()

	list := make([]*Task, 0, len(tasks))
	for _, t := range tasks {
		list = append(list, t)
	}

	writeJSON(w, http.StatusOK, list)
}

func getTaskByID(w http.ResponseWriter, r *http.Request, id string) {
	tasksMutex.RLock()
	defer tasksMutex.RUnlock()

	task, ok := tasks[id]
	if !ok {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func updateTask(w http.ResponseWriter, r *http.Request, id string) {
	var input Task
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	tasksMutex.Lock()
	defer tasksMutex.Unlock()

	task, ok := tasks[id]
	if !ok {
		// If task does not exist, create a new one with this ID
		task = &Task{
			ID:          id,
			Title:       input.Title,
			Description: input.Description,
			Completed:   input.Completed,
		}
		tasks[id] = task

		// Optional: keep nextID in sync if id is numeric and bigger
		if n, err := strconv.Atoi(id); err == nil && n >= nextID {
			nextID = n + 1
		}

		// 201 Created because we created a new resource
		writeJSON(w, http.StatusCreated, task)
		return
	}

	// If task exists, just update it
	task.Title = input.Title
	task.Description = input.Description
	task.Completed = input.Completed

	writeJSON(w, http.StatusOK, task)
}

func deleteTask(w http.ResponseWriter, r *http.Request, id string) {
	tasksMutex.Lock()
	defer tasksMutex.Unlock()

	if _, ok := tasks[id]; !ok {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	delete(tasks, id)
	w.WriteHeader(http.StatusNoContent)
}

// Helper to send JSON responses
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("error writing JSON response: %v", err)
	}
}
