package main

import (
	"io"
	"log"
	"net/http"
	"time"
)

type ForwardProxy struct {
	client *http.Client
}

func NewForwardProxies() *ForwardProxy{
	return &ForwardProxy{
		client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns: 100,
				IdleConnTimeout: 90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
			Timeout: 30 * time.Second,
		},
	}
}

func (p *ForwardProxy)ServeHTTP(w http.ResponseWriter, r *http.Request) {
	req, err := http.NewRequest(r.Method, r.URL.String(), r.Body)

	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	req.Header = r.Header.Clone()

	res, err := p.client.Do(req)
	if err != nil {
		http.Error(w, "Server Error", http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	for k, v := range res.Header {
		w.Header()[k] = v
	}

	w.WriteHeader(res.StatusCode)
	if _, err := io.Copy(w, res.Body); err != nil {
		log.Printf("Error copying response body: %v", err)
	}
}