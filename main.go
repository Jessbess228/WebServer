package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

var port = ":8080"

type Event struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

var eventQueue = make(chan Event, 1000)

func main() {
	go processEvents()

	fmt.Println("Server starting on port", port)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h1)
	mux.HandleFunc("POST /events", h2)

	http.ListenAndServe(port, mux)

}
func processEvents() {
	for event := range eventQueue { //dequeue
		fmt.Printf("Processing event: Name: %s Data: %s\n", event.Name, event.Data)
	}
}

func h1(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, you got here from a GET request"))
}

func h2(w http.ResponseWriter, r *http.Request) {

	// New Event object holds values from r.Body
	var event Event

	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	eventQueue <- event // enqueue
	fmt.Fprintf(w, "Received event: Name: %s Data: %s", event.Name, event.Data)

}
