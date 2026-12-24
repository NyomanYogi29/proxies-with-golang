package main

import (
	"context"
	"forward-proxies-go/middleware"
	"forward-proxies-go/worker"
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

	limiter := middleware.NewRateLimiter(10, 50)
	cache := middleware.NewCache(30 * time.Second)
	worker.StartCacheCleanup(ctx, cache, 1*time.Minute)

	handler := limiter.Middleware(cache.Middleware(reverse))

	reverse.StartHealthCheck(ctx, 10*time.Second)

	go func() {
		log.Fatal(http.ListenAndServe(":8081", forward))
	}()
	log.Fatal(http.ListenAndServe(":8080", handler))
}