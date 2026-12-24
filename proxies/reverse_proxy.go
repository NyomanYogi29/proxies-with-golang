package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type Backend struct {
	url *url.URL
	proxy *httputil.ReverseProxy
	alive atomic.Bool
}

type ReverseProxy struct {
	backends []*Backend
	mu sync.RWMutex
	current uint64
}

func bulldBackends(backendUrls []string) ([]*Backend, error) {
	if len(backendUrls) == 0 {
		return nil, errors.New("Backend urls cannot be empty")
	}

	backends := make([]*Backend, len(backendUrls))
	// u = urls
	for i, u := range backendUrls {
		parsedUrls, err := url.Parse(u)
		if err != nil {
			return nil, fmt.Errorf("Invalid backend url %q: %v", u, err)
		}
		
		b := &Backend{
			url: parsedUrls,
			proxy: httputil.NewSingleHostReverseProxy(parsedUrls),
		}
		b.alive.Store(true)

		backends[i] = b
	}

	return backends, nil	
}

func NewReverseProxy(backendUrls []string) (*ReverseProxy, error) {
	backends, err := bulldBackends(backendUrls)
	if err != nil {
		return nil, err
	}

	return &ReverseProxy{backends: backends}, nil
}

func (p *ReverseProxy) nextHealthyBackend() *Backend {
	p.mu.RLock()
	backends := p.backends
	p.mu.RUnlock()

	total := uint64(len(backends))
	if total == 0 {
		return nil
	}

	start := atomic.AddUint64(&p.current, 1) - 1

	for i := range total {
		idx := (start + i) % total
		if p.backends[idx].alive.Load() {
			return backends[idx]
		}
	}

	return nil
}

func (p *ReverseProxy) checkAll(client *http.Client) {
	p.mu.RLock()
	backends := p.backends
	p.mu.RUnlock()

	for _, b := range backends {
		res, err := client.Get(b.url.String())
		if err != nil {
			b.alive.Store(false)
			log.Printf("Backend down: %s (%v)", b.url, err)

			continue
		}

		res.Body.Close()

		healthy := res.StatusCode < http.StatusInternalServerError
		b.alive.Store(healthy)
	} 
}

func (p *ReverseProxy) StartHealthCheck(ctx context.Context, interval time.Duration) {
	client := &http.Client{
		Timeout: 2 * time.Second,
	}
	
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()

		p.checkAll(client)
		for {
			select {
			case <-ticker.C:
				p.checkAll(client)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (p *ReverseProxy) UpdateBakcneds(newUrls []string) error {
	backends, err := bulldBackends(newUrls)
	if err != nil {
		return err
	}

	p.mu.Lock()
	p.backends = backends
	p.mu.Unlock()

	return nil
}

func (p *ReverseProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	backend := p.nextHealthyBackend()
	if backend == nil {
		http.Error(w, "No backend services unavailable", http.StatusServiceUnavailable)
		return
	}

	backend.proxy.ServeHTTP(w, r)
}

