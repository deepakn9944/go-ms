package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/deepak/go-ms/Gorilla/handlers"
	"github.com/gorilla/mux"
)

func main() {
	// Create a logger that writes to stdout. The logger prefix helps
	l := log.New(os.Stdout, "product-api", log.LstdFlags)

	// Create handlers and inject the logger so handlers can log requests
	ph := handlers.NewProducts(l)

	sm := mux.NewRouter()

	getRouter := sm.Methods(http.MethodGet).Subrouter()
	getRouter.HandleFunc("/", ph.GetProducts)

	putRouter := sm.Methods(http.MethodPut).Subrouter()
	putRouter.HandleFunc("/{id:[0-9]+}", ph.UpdateProducts)
	putRouter.Use(ph.MiddlewareProductValidation)

	postRouter := sm.Methods(http.MethodPost).Subrouter()
	postRouter.HandleFunc("/", ph.AddProducts)
	postRouter.Use(ph.MiddlewareProductValidation)

	// Configure the HTTP server with timeouts to protect resources.
	s := &http.Server{
		Addr:         ":9090",
		Handler:      sm,
		IdleTimeout:  120 * time.Second,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
	}

	// Start server in a goroutine so we can listen for shutdown signals
	go func() {
		err := s.ListenAndServe()
		if err != nil {
			l.Fatal(err)
		}
	}()

	// Prepare channel to listen for OS signals for graceful shutdown.
	sigChan := make(chan os.Signal)
	signal.Notify(sigChan, os.Interrupt)
	signal.Notify(sigChan, os.Kill)

	// Block until a signal is received, then initiate graceful shutdown.
	sig := <-sigChan
	l.Println("Received terminate, graceful shutdown", sig)

	// Create a context with timeout for the shutdown to allow in-flight
	// requests to complete within 30 seconds before forceful shutdown.
	tc, _ := context.WithTimeout(context.Background(), 30*time.Second)
	s.Shutdown(tc)
}
