package main

import (
	"context"
	"fmt"
	"log"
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
	mux.HandleFunc("GET /", getAllHandler)
	mux.HandleFunc("POST /events", postEventHandler)
	// TO DO: for /puppies use a propagator as then the server calls another HTTP API and that API should show as a child span

	ctx := context.Background()
	setUpTracer(ctx)
	mp := setUpMetrics(ctx)
	defer func() {
		if err := mp.Shutdown(ctx); err != nil {
			log.Println(err)
		}
	}()
	http.ListenAndServe(port, tracingHandler(loggingHandler(authHandler(mux))))

}
func processEvents() {
	for event := range eventQueue { //dequeue
		fmt.Printf("Processing event: Name: %s Data: %s\n", event.Name, event.Data)
		eventQueueDepth.Add(context.Background(), -1)
	}
}
