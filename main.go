package main

import (
	"fmt"
	"log"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "David says hello from Go! You asked for: %s\n", r.URL.Path)
}

func main() {
	http.HandleFunc("/", helloHandler)

	addr := ":8080"
	log.Printf("Listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
