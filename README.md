# Intro-to-Go
# Golang: Hello World Project
### A Complete Setup & Development Guide (AI-Assisted Learning)
 
---
 
## 📖 What is Go (Golang)?
 
Go is an open-source, statically typed, compiled programming language designed by Google. It is known for:
 
- **Speed** — compiles to native machine code, runs fast
- **Simplicity** — small, clean syntax that's easy to learn
- **Concurrency** — built-in goroutines and channels for parallel work
- **Strong tooling** — formatting, testing, and dependency management built right in
Go is widely used for web servers, APIs, CLI tools, cloud infrastructure, and microservices. Tools like Docker, Kubernetes, and Terraform are all written in Go.
 
---
 
## 🧰 Prerequisites
 
| Requirement | Version |
|------------|---------|
| OS | Ubuntu 22.04 / macOS / Windows |
| Go | 1.21+ (latest stable) |
| A terminal | bash / zsh / PowerShell |
| A code editor | VS Code (recommended) |
 
> **AI Tip:** If you're unsure about any step, paste the error into your AI assistant and ask: *"I'm learning Go on Ubuntu 22.04 and got this error: [paste error]. What does it mean and how do I fix it?"*
 
---
 
## 🚀 Part 1: Install Go
 
### On Ubuntu / Linux
 
```bash
# Download the latest Go tarball (check https://go.dev/dl/ for the latest version)
wget https://go.dev/dl/go1.22.3.linux-amd64.tar.gz
 
# Remove any old Go installation and extract the new one
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.3.linux-amd64.tar.gz
 
# Add Go to your PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```
 
### On macOS
 
```bash
# Using Homebrew (recommended)
brew install go
```
 
### On Windows
 
Download and run the installer from: https://go.dev/dl/
 
### Verify the installation
 
```bash
go version
```
 
You should see something like:
```
go version go1.22.3 linux/amd64
```
 
---
 
## 🔧 Part 2: Set Up Your Workspace
 
Go uses **modules** to manage projects and dependencies. Each project is its own module.
 
### Step 1 — Create a project folder
 
```bash
mkdir hello-go
cd hello-go
```
 
### Step 2 — Initialize a Go module
 
```bash
go mod init hello-go
```
 
This creates a `go.mod` file — Go's equivalent of `package.json` (Node) or `requirements.txt` (Python). It tracks your module name and dependencies.
 
```
hello-go/
└── go.mod
```
 
---
 
## 👋 Part 3: Hello World — Three Versions
 
We'll build three progressively more interesting versions of Hello World.
 
---
 
### Version 1 — Classic Hello World (CLI)
 
Create the file:
 
```bash
nano main.go
```
 
Paste this:
 
```go
package main
 
import "fmt"
 
func main() {
    fmt.Println("Hello, World!")
}
```
 
Run it:
 
```bash
go run main.go
```
 
Output:
```
Hello, World!
```
 
**What each part means:**
 
| Code | Meaning |
|------|---------|
| `package main` | Every Go program starts in the `main` package |
| `import "fmt"` | Import the format/print standard library |
| `func main()` | Entry point — Go starts executing here |
| `fmt.Println(...)` | Print a line to the terminal |
 
---
 
### Version 2 — Hello World Web Server
 
Now let's serve Hello World over HTTP — no external libraries needed, just Go's standard library.
 
Create a new file:
 
```bash
nano server.go
```
 
Paste this:
 
```go
package main
 
import (
    "fmt"
    "net/http"
)
 
func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "<h1>Hello, World!</h1><p>Welcome to my Go web server.</p>")
}
 
func main() {
    http.HandleFunc("/", helloHandler)
 
    fmt.Println("Server running at http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
```
 
Run it:
 
```bash
go run server.go
```
 
Open your browser at: **http://localhost:8080**
 
You should see: **Hello, World!**
 
**What each part means:**
 
| Code | Meaning |
|------|---------|
| `net/http` | Go's built-in HTTP package — no install needed |
| `http.HandleFunc("/", ...)` | Register a handler for the root URL path |
| `w http.ResponseWriter` | Used to write the HTTP response back to the browser |
| `r *http.Request` | Represents the incoming HTTP request |
| `http.ListenAndServe(":8080", nil)` | Start the server on port 8080 |
 
---
 
### Version 3 — Hello World with JSON API
 
Let's make it more modern — return JSON from an API endpoint.
 
Create a new file:
 
```bash
nano api.go
```
 
Paste this:
 
```go
package main
 
import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)
 
type Response struct {
    Message   string `json:"message"`
    Timestamp string `json:"timestamp"`
    Status    string `json:"status"`
}
 
func helloAPI(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
 
    response := Response{
        Message:   "Hello, World!",
        Timestamp: time.Now().Format(time.RFC3339),
        Status:    "ok",
    }
 
    json.NewEncoder(w).Encode(response)
}
 
func homeHandler(w http.ResponseWriter, r *http.Request) {
    html := `<!DOCTYPE html>
<html>
<head><title>Hello Go</title></head>
<body style="font-family:sans-serif; max-width:600px; margin:50px auto;">
  <h1>👋 Hello, World!</h1>
  <p>This is my first Go web server.</p>
  <p>Try the <a href="/api/hello">JSON API endpoint</a>.</p>
</body>
</html>`
    fmt.Fprint(w, html)
}
 
func main() {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/api/hello", helloAPI)
 
    fmt.Println("Server running at http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
```
 
Run it:
 
```bash
go run api.go
```
 
Visit:
- **http://localhost:8080** → HTML Hello World page
- **http://localhost:8080/api/hello** → JSON response
The JSON response will look like:
```json
{
  "message": "Hello, World!",
  "timestamp": "2026-04-29T10:30:00Z",
  "status": "ok"
}
```
 
**New concepts introduced:**
 
| Concept | Explanation |
|---------|-------------|
| `struct` | A typed collection of fields — Go's way of defining data shapes |
| `json:"message"` | A struct tag — tells Go what key name to use in JSON output |
| `encoding/json` | Built-in package for encoding/decoding JSON |
| `w.Header().Set(...)` | Set HTTP response headers (e.g. Content-Type) |
| `time.Now()` | Get the current timestamp |
 
---
 
## 🏗️ Part 4: Build & Run a Compiled Binary
 
One of Go's best features is that it compiles to a single self-contained binary — no runtime, no interpreter needed.
 
```bash
# Compile to a binary
go build -o hello-server api.go
 
# Run the binary directly
./hello-server
```
 
The resulting `hello-server` file can be copied to any Linux machine and run without installing Go.
 
---
 
## 🗂️ Understanding the Project Structure
 
```
hello-go/
├── go.mod          ← Module definition & dependency list
├── go.sum          ← Checksums for dependencies (auto-generated)
├── main.go         ← Version 1: CLI Hello World
├── server.go       ← Version 2: Simple HTTP server
└── api.go          ← Version 3: JSON API server
```
 
**Key Go concepts:**
 
| Concept | Description |
|---------|-------------|
| `package` | Every `.go` file belongs to a package. Executable programs use `package main` |
| `import` | Bring in standard library or third-party packages |
| `func` | Define a function |
| `struct` | Define a custom data type with named fields |
| `:=` | Short variable declaration (type is inferred automatically) |
| `go run` | Compile and run without saving a binary |
| `go build` | Compile and save a binary |
| `go mod tidy` | Clean up unused dependencies |
 
---
 
## 🛠️ Common Go Commands Reference
 
| Command | What it does |
|---------|--------------|
| `go run <file>.go` | Compile and run a Go file |
| `go build` | Compile the project into a binary |
| `go mod init <name>` | Initialize a new Go module |
| `go mod tidy` | Add missing / remove unused dependencies |
| `go get <package>` | Download and add a dependency |
| `go fmt ./...` | Auto-format all Go files |
| `go test ./...` | Run all tests |
| `go vet ./...` | Check for common code mistakes |
| `go doc <package>` | View documentation for a package |
 
---
 
## 🤖 How to Use AI Throughout This Project
 
**For errors:**
> *"I'm learning Go and got this compile error: [paste error]. I'm on Ubuntu 22.04 with Go 1.22. What does it mean?"*
 
**For understanding syntax:**
> *"In Go, what is the difference between `:=` and `=`? When do I use each one?"*
 
**For extending the project:**
> *"I have a basic Go HTTP server. How do I add a second route `/about` that returns a different HTML page?"*
 
**For adding features:**
> *"How do I read a URL query parameter in Go's `net/http`? For example, `/api/hello?name=Alice` should respond with 'Hello, Alice!'"*
 
**For understanding concurrency:**
> *"Explain Go goroutines like I'm a beginner. Show me a simple example of running two things at the same time."*
 
---
 
## ✅ Verification Checklist
 
- [ ] `go version` prints a version number
- [ ] `go run main.go` prints `Hello, World!` in the terminal
- [ ] `go run server.go` starts a server and the browser shows the page
- [ ] `go run api.go` works and `/api/hello` returns JSON
- [ ] `go build -o hello-server api.go` creates a binary file
- [ ] `./hello-server` runs the binary successfully
---
 
## 🚀 Stretch Challenge (Optional)
 
Once your Hello World is working, try adding this to `api.go`:
 
**Accept a name via query parameter:**
 
```go
func helloAPI(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
 
    name := r.URL.Query().Get("name")
    if name == "" {
        name = "World"
    }
 
    response := Response{
        Message:   "Hello, " + name + "!",
        Timestamp: time.Now().Format(time.RFC3339),
        Status:    "ok",
    }
 
    json.NewEncoder(w).Encode(response)
}
```
 
Now test it:
- http://localhost:8080/api/hello → `"Hello, World!"`
- http://localhost:8080/api/hello?name=Alice → `"Hello, Alice!"`
---
 
## 📚 Next Steps & Resources
 
1. **Go Tour** — https://go.dev/tour — Interactive browser-based Go tutorial (official)
2. **Go by Example** — https://gobyexample.com — Short, focused code examples for every Go concept
3. **Effective Go** — https://go.dev/doc/effective_go — Official guide to writing idiomatic Go
4. **Go Standard Library** — https://pkg.go.dev/std — Documentation for every built-in package
5. **Gin Framework** — https://gin-gonic.com — Popular Go web framework, the next step after `net/http`
---
 
*Generated as part of an AI-assisted learning assignment. Language: Go 1.22+. OS: Ubuntu 22.04 / cross-platform.*
 
