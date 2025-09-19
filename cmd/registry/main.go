package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	var port = flag.String("port", "8080", "Port to run registry on")
	var backingRegistry = flag.String("backing-registry", "docker", "Type of backing registry")
	flag.Parse()

	fmt.Printf("Starting on-demand container registry...\n")
	fmt.Printf("Port: %s\n", *port)
	fmt.Printf("Backing Registry: %s\n", *backingRegistry)

	// Set up basic HTTP handlers that return appropriate errors
	// This allows tests to connect but get expected failures
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"status":"error","message":"Registry implementation not available"}`))
	})

	http.HandleFunc("/v2/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Docker-Distribution-API-Version", "registry/2.0")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"errors":[{"code":"UNAVAILABLE","message":"Registry implementation not available"}]}`))
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented)
		w.Write([]byte(`{"error":"Registry endpoints not implemented yet"}`))
	})

	// Start server that will fail after a short time
	server := &http.Server{
		Addr:    ":" + *port,
		Handler: nil,
	}

	go func() {
		// Let server run briefly then exit with error
		time.Sleep(2 * time.Second)
		log.Println("ERROR: Registry implementation not available - exiting")
		os.Exit(1)
	}()

	fmt.Printf("Starting server on port %s (will fail - implementation pending)\n", *port)
	if err := server.ListenAndServe(); err != nil {
		log.Printf("Server error: %v", err)
		os.Exit(1)
	}
}