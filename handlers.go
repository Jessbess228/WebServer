package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// GET /
func getAllHandler(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "getAll")
	defer span.End()
	_ = ctx
	w.Write([]byte("Hello, you got here from a GET request"))
}

// POST /events
func postEventHandler(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "postEvent")
	defer span.End()
	_ = ctx

	var event Event

	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	eventQueue <- event // enqueue
	fmt.Fprintf(w, "Received event: Name: %s Data: %s", event.Name, event.Data)

}

// Traces
func tracingHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), r.Method+" "+r.URL.Path)
		defer span.End()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Logs
func loggingHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), "logging")
		log.Printf("started %s %s", r.Method, r.URL.Path)
		defer span.End()
		next.ServeHTTP(w, r.WithContext(ctx))
		log.Printf("finished %s %s", r.Method, r.URL.Path)
	})
}

// Auth
func authHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// check credentials, then:
		ctx, span := tracer.Start(r.Context(), "auth")
		defer span.End()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
