package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const defaultPort = "8080"

func resolvePort(env func(string) string) string {
	if port := env("PORT"); port != "" {
		return port
	}
	return defaultPort
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, World!")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", helloHandler)
	mux.HandleFunc("/healthz", healthHandler)
	return mux
}

// newServer configures explicit timeouts so slow or idle clients cannot hold
// connections open indefinitely.
func newServer(port string) *http.Server {
	return &http.Server{
		Addr:              ":" + port,
		Handler:           newMux(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func main() {
	srv := newServer(resolvePort(os.Getenv))

	log.Printf("Server starting on port %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
