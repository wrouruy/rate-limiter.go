package main

import (
	"fmt"
	"net/http"
	"flag"
	"log"
	"strconv"
)

func rateLimitHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h1>429 Too Many Requests</h1>")
}

func handle(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h1>hello, world!</h1>")
}

func main() {
	port, rateLimit := parseFlags()

	ipStorage := make(map[string][]int)
	http.HandleFunc("/", rateLimiter(&ipStorage, rateLimit, handle, rateLimitHandler))

	fmt.Println("starting server at port " + port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("err: while creating server: %v", err)
	}
}

func parseFlags() (string, int) {
	var (
		port      int
		rateLimit int
	)

	flag.IntVar(&port, "port", 8080, "")
	flag.IntVar(&port, "p", 8080, "")

	flag.IntVar(&rateLimit, "rate-limit", 10, "")

	flag.Parse()

	return ":" + strconv.Itoa(port), rateLimit
}
