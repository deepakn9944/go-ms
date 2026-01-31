# Go HTTP Server

## 1) Repository files 
- `main.go` : server entry point and graceful shutdown
- `handlers/hello.go` : `Hello` handler implementation
- `handlers/goodbye.go` : `Goodbye` handler implementation
---

## 2) How the server is created 

1. Create a logger:

```go
l := log.New(os.Stdout, "product-api", log.LstdFlags)
```

2. Create handler instances that implement `http.Handler` (they have `ServeHTTP` methods):

```go
hh := handlers.NewHello(l)
gh := handlers.NewGoodbye(l)
```

3. Create a `ServeMux` (router) and register handlers:

```go
sm := http.NewServeMux()
sm.Handle("/", hh)
sm.Handle("/goodbye", gh)
```

4. Create an `http.Server` with timeouts and the mux as Handler:

```go
s := &http.Server{
    Addr:    ":9090",
    Handler: sm,
    // timeouts...
}
```

5. Start server in a goroutine so the main goroutine can wait for OS signals:

```go
go func() { s.ListenAndServe() }()
```

6. Listen for termination signals and perform graceful shutdown:

```go
sigChan := make(chan os.Signal)
signal.Notify(sigChan, os.Interrupt)
signal.Notify(sigChan, os.Kill)

sig := <-sigChan
s.Shutdown(ctx)
```

---

## 3) What is a `http.Handler` and how handlers work

- An `http.Handler` is any type that implements `ServeHTTP(http.ResponseWriter, *http.Request)`.
- When the server receives a request, the mux calls the matching Handler's `ServeHTTP`.
- In this project the handlers are types (`Hello`, `Goodbye`) with `ServeHTTP` methods. This lets handlers carry dependencies (like `*log.Logger`) via fields.

Benefits of handler types:
- Dependency injection (logger, DB, etc.)
- Cleaner organization for larger projects

Example of method call flow:
`Request -> ServeMux -> Hello.ServeHTTP(rw, r)`

---

## 4) Default mux vs custom `ServeMux`

- Default mux: `http.DefaultServeMux`. You register handlers with `http.HandleFunc` or `http.Handle` and pass `nil` to `ListenAndServe`.
- Custom mux: `http.NewServeMux()` gives an explicit router instance you pass to `http.Server{ Handler: mux }`.

Why prefer custom mux in real apps:
- Clear ownership (not global)
- Easier to test and compose
- Avoid conflicts when different packages register global routes

In this project we use a custom `ServeMux` (`sm`) and pass it to `http.Server`.

---

## 5) `ResponseWriter` and `*http.Request`

- `http.ResponseWriter` : used to set headers, status code, and write body.
  - `rw.Header().Set("Content-Type", "..." )`
  - `rw.WriteHeader(http.StatusOK)`
  - `rw.Write([]byte("..."))` or `fmt.Fprintf(rw, "...")`

- `*http.Request` : holds request data:
  - `r.Method` (GET/POST/etc)
  - `r.URL.Path`, `r.URL.Query()`
  - `r.Header`
  - `r.Body` (io.ReadCloser) : read with `io.ReadAll` or `json.Decoder`.

---

## 6) Ways to pass data from client to server

1. Request body (POST/PUT) : `r.Body`
2. Query parameters : `r.URL.Query().Get("name")`
3. Path segments : parse `r.URL.Path` or use a router that supports params
4. Headers : `r.Header.Get("Authorization")`

Examples are inside the code (see `hello.go` reading `r.Body`).

---

## 7) Graceful shutdown

- The server is started in a goroutine so main can wait for signals.
- On receiving `os.Interrupt` or `os.Kill` the program calls `s.Shutdown(ctx)` which:
  - Stops accepting new connections
  - Waits for existing handlers to finish (until context deadline)

This prevents requests being dropped abruptly during shutdown.

---

## 8) How to build and run (commands)

From project root (`/home/deepak/learning/go-ms/ms_basic_02`):

```bash
# Build
go build ./...

# Run (build+run)
go run main.go

# Run the produced binary (if build created it), e.g.:
./go-ms   # or the binary name
```

## 9) Test endpoints (curl examples)

```bash
# 1) POST body to root handler (Hello)
curl -X POST http://localhost:9090/ -d "Deepak"
# Expected response: Hello Deepak

# 2) GET goodbye
curl http://localhost:9090/goodbye
# Expected response: Goodbye World

# 3) Send custom header
curl -H "Authorization: Bearer token123" http://localhost:9090/
```

---

## 10) Notes / tips

- Use `http.NewServeMux()` for non-trivial services.
- Keep handlers small and focused; inject dependencies using handler types.
- Always set reasonable `ReadTimeout` and `WriteTimeout` on `http.Server` to protect resources.
- Use `context` in your handlers when interacting with external resources so shutdown can cancel work.

---

## 11) What is Context and Logger

### Context
Context is like a "control panel" for your Go program. It helps you:
- **Cancel operations**: Tell functions to stop if something goes wrong or times out
- **Set timeouts**: Make sure things don't run forever
- **Pass data**: Share information between functions without using global variables

Think of it as a "remote control" that lets you manage and stop background tasks safely.

#### How Context is Implemented (Simple Example)
In your code, context is used for graceful shutdown:

```go
// Create a context with a 30-second timeout
tc, _ := context.WithTimeout(context.Background(), 30*time.Second)

// Use it to shutdown the server gracefully
s.Shutdown(tc)
```

This tells the server: "Stop accepting new requests and wait up to 30 seconds for current ones to finish."

### Logger
Logger is like a "diary" or "notebook" for your program. It lets you:
- **Write messages**: Record what's happening in your code
- **Track errors**: Note when things go wrong
- **Debug issues**: See step-by-step what your program is doing

Instead of printing to the screen randomly, you use a logger to keep organized records of your program's life.

#### How Logger is Implemented (Simple Example)
In your code, logger is created and used like this:

```go
// Create a logger that writes to console with a prefix
l := log.New(os.Stdout, "product-api", log.LstdFlags)

// Pass it to handlers so they can log
hh := handlers.NewHello(l)
gh := handlers.NewGoodbye(l)
```

Inside handlers, you use it to write messages:

```go
func (h *Hello) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
    h.l.Println("Hello handler")  // Writes to console: "product-api Hello handler"
    // ... rest of code
}
```

This keeps all logs organized with the same format and prefix.

---

