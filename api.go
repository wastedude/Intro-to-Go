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
