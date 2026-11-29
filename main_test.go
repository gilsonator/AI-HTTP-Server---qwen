package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer() *Server {
	return &Server{
		Repo: NewMemoryRepository(),
	}
}

func TestHealthGET(t *testing.T) {
	srv := newTestServer()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	srv.handleHealth(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
}

func TestHealthRejectsPOST(t *testing.T) {
	srv := newTestServer()

	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()

	srv.handleHealth(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"status = %d, want %d",
			rec.Code,
			http.StatusMethodNotAllowed,
		)
	}

	if got := rec.Header().Get("Allow"); got != "GET" {
		t.Errorf("Allow = %q, want GET", got)
	}
}

func TestGetTasksInitiallyEmpty(t *testing.T) {
	srv := newTestServer()

	req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	rec := httptest.NewRecorder()

	srv.handleGetTasks(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var tasks []Task

	if err := json.NewDecoder(rec.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(tasks) != 0 {
		t.Fatalf("got %d tasks, want 0", len(tasks))
	}
}

func TestCreateTask(t *testing.T) {
	srv := newTestServer()

	body := `{
		"title": "Test Qwen API",
		"completed": false
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/tasks",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	srv.handleCreateTask(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			rec.Code,
			http.StatusCreated,
			rec.Body.String(),
		)
	}

	var task Task

	if err := json.NewDecoder(rec.Body).Decode(&task); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if task.ID != 1 {
		t.Errorf("ID = %d, want 1", task.ID)
	}

	if task.Title != "Test Qwen API" {
		t.Errorf("Title = %q, want %q", task.Title, "Test Qwen API")
	}

	if task.Completed {
		t.Errorf("Completed = true, want false")
	}
}

func TestCreateTaskRejectsEmptyTitle(t *testing.T) {
	testCreateTaskStatus(
		t,
		`{"title":"","completed":false}`,
		"application/json",
		http.StatusBadRequest,
	)
}

func TestCreateTaskRejectsWhitespaceTitle(t *testing.T) {
	testCreateTaskStatus(
		t,
		`{"title":"     ","completed":false}`,
		"application/json",
		http.StatusBadRequest,
	)
}

func TestCreateTaskRejectsUnknownField(t *testing.T) {
	testCreateTaskStatus(
		t,
		`{
			"title":"Test",
			"completed":false,
			"surprise":"unexpected"
		}`,
		"application/json",
		http.StatusBadRequest,
	)
}

func TestCreateTaskRejectsMultipleJSONValues(t *testing.T) {
	body := `{"title":"First","completed":false}` +
		`{"title":"Second","completed":false}`

	testCreateTaskStatus(
		t,
		body,
		"application/json",
		http.StatusBadRequest,
	)
}

func TestCreateTaskRejectsMalformedJSON(t *testing.T) {
	testCreateTaskStatus(
		t,
		`{"title":"Broken JSON","completed":false`,
		"application/json",
		http.StatusBadRequest,
	)
}

func TestCreateTaskRejectsWrongContentType(t *testing.T) {
	testCreateTaskStatus(
		t,
		`{"title":"Wrong content type","completed":false}`,
		"text/plain",
		http.StatusUnsupportedMediaType,
	)
}

func TestCreateTaskAllowsJSONCharset(t *testing.T) {
	testCreateTaskStatus(
		t,
		`{"title":"JSON charset test","completed":false}`,
		"application/json; charset=utf-8",
		http.StatusCreated,
	)
}

func TestCreateTaskRejectsLongTitle(t *testing.T) {
	title := strings.Repeat("A", 501)

	body, err := json.Marshal(map[string]any{
		"title":     title,
		"completed": false,
	})
	if err != nil {
		t.Fatalf("marshal test body: %v", err)
	}

	testCreateTaskStatus(
		t,
		string(body),
		"application/json",
		http.StatusBadRequest,
	)
}

func TestCreateTaskRejectsOversizedBody(t *testing.T) {
	title := strings.Repeat("A", 1_100_000)

	body, err := json.Marshal(map[string]any{
		"title":     title,
		"completed": false,
	})
	if err != nil {
		t.Fatalf("marshal test body: %v", err)
	}

	testCreateTaskStatus(
		t,
		string(body),
		"application/json",
		http.StatusRequestEntityTooLarge,
	)
}

func TestCreatedTasksCanBeListed(t *testing.T) {
	srv := newTestServer()

	createBody := `{"title":"Persist me","completed":true}`

	createReq := httptest.NewRequest(
		http.MethodPost,
		"/api/tasks",
		strings.NewReader(createBody),
	)
	createReq.Header.Set("Content-Type", "application/json")

	createRec := httptest.NewRecorder()
	srv.handleCreateTask(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf(
			"create status = %d, want %d",
			createRec.Code,
			http.StatusCreated,
		)
	}

	getReq := httptest.NewRequest(
		http.MethodGet,
		"/api/tasks",
		nil,
	)
	getRec := httptest.NewRecorder()

	srv.handleGetTasks(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf(
			"GET status = %d, want %d",
			getRec.Code,
			http.StatusOK,
		)
	}

	var tasks []Task

	if err := json.NewDecoder(getRec.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode tasks: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("got %d tasks, want 1", len(tasks))
	}

	if tasks[0].Title != "Persist me" {
		t.Errorf(
			"title = %q, want %q",
			tasks[0].Title,
			"Persist me",
		)
	}

	if !tasks[0].Completed {
		t.Error("Completed = false, want true")
	}
}

func testCreateTaskStatus(
	t *testing.T,
	body string,
	contentType string,
	wantStatus int,
) {
	t.Helper()

	srv := newTestServer()

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/tasks",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", contentType)

	rec := httptest.NewRecorder()

	srv.handleCreateTask(rec, req)

	if rec.Code != wantStatus {
		t.Fatalf(
			"status = %d, want %d; response body = %s",
			rec.Code,
			wantStatus,
			rec.Body.String(),
		)
	}
}
