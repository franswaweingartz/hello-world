package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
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

func main() {
	port := resolvePort(os.Getenv)

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, newMux()))
}
