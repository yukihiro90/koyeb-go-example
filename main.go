package main

import (
	"fmt"
	"net/http"
)

func main() {
	port := 8080

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: nil,
	}

	http.HandleFunc("/", hello)

	fmt.Printf("Starting server on port %d...\n", port)
	server.ListenAndServe()
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, World!")
}
