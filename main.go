package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// livenessProbe handles the liveness check.
// It always returns a 200 OK, indicating the application is running.
func livenessProbe(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	n, err := fmt.Fprintf(w, "Liveness probe successful!")
	if err != nil {
		log.Printf("Error writing response: %v", err)
	} else {
		log.Printf("Liveness probe response size: %d bytes", n)
	}
}

// readinessProbe handles the readiness check.
// A real-world probe might check external dependencies, like a database connection.
// For this example, it also always returns a 200 OK.
func readinessProbe(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	n, err := fmt.Fprintf(w, "Readiness probe successful!")
	if err != nil {
		log.Printf("Error writing response: %v", err)
	} else {
		log.Printf("Readiness probe response size: %d bytes", n)
	}
}

// helloHandler handles the /hello endpoint.
func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	n, err := fmt.Fprintf(w, "Hello, you!")
	if err != nil {
		log.Printf("Error writing response: %v", err)
	} else {
		log.Printf("Hello handler response size: %d bytes", n)
	}
}

// helloNameHandler handles the /hello/{name} endpoint.
func helloNameHandler(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	w.WriteHeader(http.StatusOK)
	n, err := fmt.Fprintf(w, "Hello, %s", name)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	} else {
		log.Printf("Hello name handler response size: %d bytes", n)
	}
}

func main() {
	// The HTTP router and server are handled by the standard library.
	// No external dependencies are needed for this simple case.
	mux := http.NewServeMux()

	// Probes
	mux.HandleFunc("/healthz", livenessProbe)
	mux.HandleFunc("/readyz", readinessProbe)

	// User-facing endpoints
	mux.HandleFunc("/hello", helloHandler)
	mux.HandleFunc("/hello/{name}", helloNameHandler)

	// Get port from environment variable, defaulting to 8080.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting server on port %s...", port)

	// Start the server
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
