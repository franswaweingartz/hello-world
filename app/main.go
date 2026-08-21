package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// textHandler returns a handler that writes body as a plain-text response.
func textHandler(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(status)
		fmt.Fprintln(w, body)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.Handle("/", textHandler(http.StatusOK, "Hello, World!"))
	http.Handle("/healthz", textHandler(http.StatusOK, "ok"))

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
