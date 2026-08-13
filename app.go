package main

import (
	"fmt"
	"net/http"
	"log"
)

func rateLimitHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h1>429 Too Many Requests</h1>")
}

func handle(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h1>hello, world!</h1>")
}

func main() {
	port := ":8080"

	ipStorage := make(map[string][]int)
	http.HandleFunc("/", rateLimiter(&ipStorage, 5, handle, rateLimitHandler))

	fmt.Println("starting server at port " + port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("err: while creating server: %v", err)
	}
}
