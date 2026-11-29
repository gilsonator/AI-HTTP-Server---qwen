# AI HTTP Server - Qwen

A small cross-platform Go HTTP API project used to test, review, and validate AI-generated Go code.

The project started as a simple in-memory task API generated and reviewed with local AI models. It is also a practical sandbox for Go development, HTTP API validation, automated testing, race detection, and Windows/Linux interoperability.

## Features

The API currently provides:

- `GET /health` - health check
- `GET /api/tasks` - list tasks
- `POST /api/tasks` - create a task
- Thread-safe in-memory task storage using `sync.RWMutex`
- JSON request validation
- Unknown JSON field rejection
- Trailing/multiple JSON value rejection
- Whitespace-only title rejection
- Maximum title length validation
- Request body size limiting
- Content-Type validation
- `405 Method Not Allowed` responses with `Allow` headers
- HTTP server read/write/idle timeouts

## Project layout

```text
AI HTTP Server - qwen/
|-- go.mod
|-- main.go
|-- main_test.go
|-- README.md
|-- .gitignore
`-- scripts/
    |-- test-task-api.ps1
    |-- createtask.ps1
    |-- createtask2.ps1
    |-- createtask3.ps1
    `-- createtask4.ps1
```

Generated binaries and test-output files should not be committed.

## Requirements

- Go version specified by `go.mod`
- PowerShell 7+ for the optional Windows integration-test script
- Linux, WSL, or Windows can be used for normal Go development

## Build and test

### Linux / WSL

Format the project:

```bash
gofmt -w .
```

Run static analysis:

```bash
go vet ./...
```

Run all Go tests:

```bash
go test ./...
```

Run verbose tests:

```bash
go test -v ./...
```

Run tests with Go's race detector:

```bash
go test -race ./...
```

Build a Linux executable:

```bash
go build -o ai-http-server .
```

Run it:

```bash
./ai-http-server
```

The server listens on port `8080` unless the implementation is changed to use another address.

### Windows / PowerShell

Format the project:

```powershell
gofmt -w .
```

Run static analysis:

```powershell
go vet ./...
```

Run the tests:

```powershell
go test ./...
```

Run verbose tests:

```powershell
go test -v ./...
```

Build a Windows executable:

```powershell
go build -o main.exe .
```

Run it:

```powershell
.\main.exe
```

> The Go race detector requires cgo and a suitable C compiler on Windows. If that toolchain is not installed, run `go test -race ./...` from WSL/Linux instead.

## Cross-platform workflow

A useful workflow for this project is to run the API inside WSL while exercising it from Windows PowerShell.

### Terminal 1 - WSL

```bash
go test ./...
go test -race ./...
go build -o ai-http-server .
./ai-http-server
```

### Terminal 2 - Windows PowerShell

From the project directory:

```powershell
.\scripts\test-task-api.ps1
```

The Windows integration tests can access the server through:

```text
http://localhost:8080
```

This provides two complementary levels of testing:

1. Go tests exercise handlers and repository behaviour directly.
2. The PowerShell script exercises the running server over HTTP.

## Cross-compile Windows executable from WSL

For this pure-Go project, a Windows executable can also be produced from WSL:

```bash
GOOS=windows GOARCH=amd64 go build -o main.exe .
```

Run the resulting `main.exe` from Windows rather than Linux.

## API examples

### Health check

```http
GET /health
```

Expected successful response:

```json
{
  "status": "ok"
}
```

### List tasks

```http
GET /api/tasks
```

### Create a task

```http
POST /api/tasks
Content-Type: application/json
```

Example body:

```json
{
  "title": "Test local AI generated Go code",
  "completed": false
}
```

## Validation behaviour

The automated tests currently exercise behaviour including:

- empty titles are rejected
- whitespace-only titles are rejected
- titles over the configured maximum length are rejected
- malformed JSON is rejected
- unknown JSON fields are rejected
- multiple JSON values in one request are rejected
- non-JSON Content-Type values are rejected
- `application/json; charset=utf-8` is accepted
- oversized request bodies are rejected with HTTP `413`
- unsupported methods return HTTP `405` and appropriate `Allow` headers

## Running the PowerShell integration tests

Run:

```powershell
.\scripts\test-task-api.ps1
```

To save all PowerShell output while also displaying it:

```powershell
.\scripts\test-task-api.ps1 *>&1 |
    Tee-Object -FilePath .\scripts\output.txt
```

If Windows marks a downloaded script as coming from the Internet, review the script and then unblock that specific file if appropriate:

```powershell
Unblock-File .\scripts\test-task-api.ps1
```

## Development verification

Before committing a Go change, run:

### Windows

```powershell
gofmt -w .
go vet ./...
go test ./...
go build .
```

### WSL / Linux

```bash
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
go build .
```

## Purpose of the project

This repository is intentionally small. It is being used to compare local AI coding models and to measure generated code against objective checks rather than relying purely on how convincing an AI response looks.

The workflow is:

```text
AI code generation / review
        |
        v
gofmt + go vet
        |
        v
go test
        |
        v
go test -race (Linux/WSL)
        |
        v
go build
        |
        v
PowerShell HTTP integration tests
```

Compiler errors, test failures, HTTP behaviour, and race-detector results provide concrete feedback for evaluating and improving AI-generated code.

## Future ideas

Possible future additions include:

- concurrent repository tests
- PostgreSQL-backed repository implementation
- graceful shutdown
- structured application logging
- JSON-formatted API error responses
- configuration through environment variables
- CI automation for formatting, vetting, tests, race tests, and builds

