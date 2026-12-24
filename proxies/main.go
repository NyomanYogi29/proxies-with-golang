package main

import (
	"context"
	"log"
	"net/http"
	"time"
)

func main() {
	backends := []string{"http://localhost:8000"}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	forward := NewForwardProxies()
	reverse, err := NewReverseProxy(backends)
	if err != nil {
		log.Fatal(err)
	}

	reverse.StartHealthCheck(ctx, 10*time.Second)

	go func() {
		log.Fatal(http.ListenAndServe(":8081", forward))
	}()
	log.Fatal(http.ListenAndServe(":8080", reverse))
}