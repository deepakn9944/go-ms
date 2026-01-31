# Basic Microservice

## 1) Basic microservice

```go
// filepath: /home/deepak/learning/go-ms/main.go
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	// Handler 1: Root path
	http.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		log.Println("Hello World")
		d, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(rw, "ooops", http.StatusBadRequest)
		}
		fmt.Fprintf(rw, "Hello %s \n", d)
	})

	// Handler 2: Goodbye path
	http.HandleFunc("/goodbye", func(rw http.ResponseWriter, r *http.Request) {
		log.Println("Goodbye World")
	})

	// Start server using DefaultServeMux (nil)
	http.ListenAndServe(":9090", nil)
}
```

## 2) Flow in your code:

```
Request: curl -v -X POST http://localhost:9090 -d "Deepak"
        ↓
DefaultServeMux routes to "/" handler
        ↓
Handler logs "Hello World"
        ↓
Reads body: "Deepak"
        ↓
Sends response: "Hello Deepak"
```

## 3) Terminal Commands

```bash
# Start server
go run main.go

# Test 1: POST with body
curl -X POST http://localhost:9090 -d "Deepak"
# Output: Hello Deepak

# Test 2: Goodbye path
curl -v http://localhost:9090/goodbye
# Output: (No response, just logs "Goodbye World" on server)

# Test 3: POST with JSON
curl -X POST http://localhost:9090 -d "Alice"
# Output: Hello Alice
```
---
## 4) Breakdown
### 1. Creating a Server

```go
http.ListenAndServe(":9090", nil)
```

- `:9090` - Port number where server listens
- `nil` - Uses the default server multiplexer (router)
- This blocks forever, waiting for requests

---

### 2. Default Server Mux (Router) 

#### What is a Mux?
**Mux = Multiplexer** - A router that directs incoming requests to the correct handler based on URL paths.

#### Default Mux vs Custom Mux

When you pass `nil` as the second argument to `ListenAndServe`, Go uses `http.DefaultServeMux`:

```go
// Using nil (Default Mux)
http.HandleFunc("/", handler1)
http.HandleFunc("/goodbye", handler2)
http.ListenAndServe(":9090", nil)  // Uses http.DefaultServeMux

// Equivalent to:
http.DefaultServeMux.HandleFunc("/", handler1)
http.DefaultServeMux.HandleFunc("/goodbye", handler2)
http.ListenAndServe(":9090", http.DefaultServeMux)

// Creating Custom Mux
mux := http.NewServeMux()
mux.HandleFunc("/", handler1)
mux.HandleFunc("/goodbye", handler2)
http.ListenAndServe(":9090", mux)
```

#### How Default Mux Routes Requests

```
Client Request: GET http://localhost:9090/goodbye
        ↓
Server receives on port 9090
        ↓
DefaultServeMux checks routes:
  - Does "/goodbye" match "/" ? No
  - Does "/goodbye" match "/goodbye" ? YES ✓
        ↓
Calls the handler function for "/goodbye"
        ↓
Handler executes and sends response
```

### 3. HTTP Handler Basics

#### What is a Handler?
A function that processes HTTP requests and sends responses.

```go
func MyHandler(rw http.ResponseWriter, r *http.Request) {
    // Process request
    // Write response
}
```

#### Handler Signature (Both parameters are mandatory)
```go
func(http.ResponseWriter, *http.Request)
```

---

### 4. ResponseWriter

`http.ResponseWriter` - Object to send responses back to client

```go
rw http.ResponseWriter
```

Key methods:

| Method | What it does | Example |
|--------|------------|---------|
| `rw.Write()` | Send raw bytes | `rw.Write([]byte("Hello"))` |
| `rw.WriteHeader()` | Set HTTP status code | `rw.WriteHeader(http.StatusOK)` |
| `fmt.Fprintf(rw, ...)` | Send formatted text | `fmt.Fprintf(rw, "Hello %s", name)` |
| `json.NewEncoder(rw).Encode()` | Send JSON | Send structured data |
| `rw.Header().Set()` | Set response header | `rw.Header().Set("Content-Type", "text/html")` |

Easy example:
```go
http.HandleFunc("/greeting", func(rw http.ResponseWriter, r *http.Request) {
    rw.Header().Set("Content-Type", "text/plain")
    rw.WriteHeader(http.StatusOK)           // Status: 200 OK
    fmt.Fprintf(rw, "Welcome to Go!")       // Response body
})
```

---

### 5. Request

`*http.Request` - Object containing request details from client

Key fields/methods:

| Field/Method | What it contains | Example |
|-------------|-----------------|---------|
| `r.Method` | HTTP method | `GET`, `POST`, `PUT`, `DELETE` |
| `r.URL.Path` | URL path | `/hello` from `http://localhost:9090/hello` |
| `r.Header` | Request headers | `Content-Type`, `Authorization` |
| `r.Body` | Request body (data sent) | Form data, JSON, plain text |
| `r.URL.Query()` | URL parameters | `?name=Deepak&age=25` |

**Easy example:**
```go
http.HandleFunc("/info", func(rw http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(rw, "Method: %s\n", r.Method)        // GET, POST, etc
    fmt.Fprintf(rw, "Path: %s\n", r.URL.Path)        // /info
    fmt.Fprintf(rw, "Query: %s\n", r.URL.Query())    // URL parameters
})
```

---

###  Key Takeaways

| Concept | Purpose |
|---------|---------|
| `DefaultServeMux` | Global router that matches URL paths to handlers |
| `HandleFunc()` | Register URL paths to handlers in DefaultServeMux |
| `nil` in ListenAndServe | Use DefaultServeMux |
| `ResponseWriter` | Write response to client |
| `*Request` | Read request data from client |
| `r.Body` | Get POST/PUT data |
| `r.URL.Query()` | Get URL parameters |
| `r.Method` | Check HTTP method (GET/POST/etc) |
