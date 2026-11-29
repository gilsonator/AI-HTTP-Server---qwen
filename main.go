package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// --- Models ---

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// --- Repository Layer ---

// TaskRepository defines the behavior for data operations.
type TaskRepository interface {
	GetAll() ([]Task, error)
	Create(title string, completed bool) (Task, error)
}

// MemoryRepository is an in-memory implementation of TaskRepository.
type MemoryRepository struct {
	mu     sync.RWMutex
	tasks  []Task
	nextID int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		tasks:  []Task{},
		nextID: 1,
	}
}

func (r *MemoryRepository) GetAll() ([]Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cp := make([]Task, len(r.tasks))
	copy(cp, r.tasks)
	return cp, nil
}

func (r *MemoryRepository) Create(title string, completed bool) (Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	newTask := Task{
		ID:        r.nextID,
		Title:     title,
		Completed: completed,
	}
	r.tasks = append(r.tasks, newTask)
	r.nextID++
	return newTask, nil
}

// --- Handler Layer ---

type Server struct {
	Repo TaskRepository
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleGetTasks(w http.ResponseWriter, _ *http.Request) {
	tasks, err := s.Repo.GetAll()
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

type CreateTaskInput struct {
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB max body size

	var input CreateTaskInput

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(
			w,
			"Content-Type must be application/json",
			http.StatusUnsupportedMediaType,
		)
		return
	}

	if err := dec.Decode(&input); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(
				w,
				"Request body too large",
				http.StatusRequestEntityTooLarge,
			)
			return
		}

		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Reject a second JSON value or trailing garbage.
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		http.Error(
			w,
			"Invalid JSON: unexpected trailing data",
			http.StatusBadRequest,
		)
		return
	}

	const maxTitleLength = 500

	title := strings.TrimSpace(input.Title)

	if title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if utf8.RuneCountInString(title) > maxTitleLength {
		http.Error(
			w,
			"Title must be 500 characters or less",
			http.StatusBadRequest,
		)
		return
	}

	task, err := s.Repo.Create(title, input.Completed)
	if err != nil {
		http.Error(
			w,
			"Internal server error",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(task)
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.handleGetTasks(w, r)

		case http.MethodPost:
			s.handleCreateTask(w, r)

		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
		}
	})

	return mux
}

// --- Main ---

func main() {
	repo := NewMemoryRepository()
	srv := &Server{Repo: repo}
	mux := srv.routes()

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	fmt.Println("Server starting on :8080...")
	if err := server.ListenAndServe(); err != nil {
		fmt.Printf("Server failed: %s\n", err)
	}
}
