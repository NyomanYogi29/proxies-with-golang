package middleware

import (
	"bytes"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"
)

type cacheEntry struct {
	statusCode int
	header http.Header
	body []byte
	expiresAt time.Time
}

type Cache struct {
	mu sync.RWMutex
	entries map[string]cacheEntry
	ttl time.Duration
}

func NewCache(ttl time.Duration) *Cache {
	return &Cache{
		entries: make(map[string]cacheEntry),
		ttl: ttl,
	}
}

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	body bytes.Buffer
}

func (rec *responseRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

func (rec *responseRecorder) Write(b []byte) (int, error) {
	rec.body.Write(b)
	return rec.ResponseWriter.Write(b)
}

func (c *Cache) DeleteExpired() int {
	now := time.Now()
	deleted := 0

	c.mu.Lock()
	for key, entry := range c.entries {
		if now.After(entry.expiresAt) {
			delete(c.entries, key)
			deleted++
		}
	}
	c.mu.Unlock()

	return deleted
}

func (c *Cache) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" {
			next.ServeHTTP(w, r)
			return
		}

		key := r.Method + ":" + r.URL.RequestURI()

		c.mu.RLock()
		entry, found := c.entries[key]
		c.mu.RUnlock()

		if found && time.Now().Before(entry.expiresAt) {
			maps.Copy(w.Header(), entry.header)

			w.Header().Set("X-Cache", "HIT")
			w.WriteHeader(entry.statusCode)

			_, _ = w.Write(entry.body)

			return
		}

		rec := &responseRecorder{
			ResponseWriter: w,
			statusCode: http.StatusOK,
		}

		rec.Header().Set("X-Cache", "MISS")
		next.ServeHTTP(rec, r)

		cc := strings.ToLower(rec.Header().Get("Cache-Control"))
		cacheable := !strings.Contains(cc, "no-store") && !strings.Contains(cc, "private")

		if rec.statusCode == http.StatusOK && cacheable {
			c.mu.Lock()
			c.entries[key] = cacheEntry{
				statusCode: rec.statusCode,
				header: rec.Header().Clone(),
				body: rec.body.Bytes(),
				expiresAt: time.Now().Add(c.ttl),
			}

			c.mu.Unlock()
		}
	})
}