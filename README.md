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

## ⚠️ Part 4: Common Errors & How to Resolve Them

---

### Error: `command not found: go`

```
bash: go: command not found
```

**Cause:** Go binary is not in your PATH.

**Fix:**
```bash
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

---

### Error: `declared and not used`

```
./main.go:6:2: x declared and not used
```

**Cause:** Go does not allow unused variables — it's a compile error, not a warning.

**Fix:** Remove the variable or explicitly discard it:
```go
_ = x  // discard the value
```

---

### Error: `imported and not used`

```
./main.go:4:2: "fmt" imported and not used
```

**Cause:** Same rule applies to imports — unused ones won't compile.

**Fix:** Remove the unused import from your file.

---

### Error: `no required module provides package`

```
no required module provides package github.com/some/pkg
```

**Cause:** External package hasn't been downloaded yet.

**Fix:**
```bash
go get github.com/some/pkg
# or clean up all dependencies at once
go mod tidy
```

---

### Error: `listen tcp :8080: bind: address already in use`

```
listen tcp :8080: bind: address already in use
```

**Cause:** Another process is already using port 8080.

**Fix:**
```bash
# Find the process using port 8080
lsof -i :8080
kill -9 <PID>

# Or just change the port in your code
http.ListenAndServe(":9090", nil)
```

---

### Error: `go.mod file not found`

```
go: go.mod file not found in current directory or any parent directory
```

**Cause:** Running `go run` outside of an initialized module.

**Fix:**
```bash
go mod init your-module-name
```

---

### Error: type mismatch / `cannot use X as type Y`

**Cause:** Go is strictly typed — implicit type conversion doesn't exist.

**Fix:** Convert explicitly:
```go
var x int = 42
var y float64 = float64(x)
```

---

## 📚 Part 5: Reference Resources

### Official

| Resource | URL |
|----------|-----|
| Go Official Site | https://go.dev |
| Download Go | https://go.dev/dl/ |
| Standard Library Docs | https://pkg.go.dev/std |
| Go Module Reference | https://go.dev/ref/mod |
| Effective Go (style guide) | https://go.dev/doc/effective_go |
| Go Tour (interactive) | https://go.dev/tour/ |
| Go Playground | https://play.golang.org |

### Learning

| Resource | URL |
|----------|-----|
| Go by Example | https://gobyexample.com |
| Learn Go with Tests | https://quii.gitbook.io/learn-go-with-tests |
| Go Bootcamp (free book) | https://www.golangbootcamp.com |
| Gophercises (exercises) | https://gophercises.com |

### Community

| Resource | URL |
|----------|-----|
| r/golang | https://reddit.com/r/golang |
| Gopher Slack | https://gophers.slack.com |
| Go Forum | https://forum.golangbridge.org |

---
