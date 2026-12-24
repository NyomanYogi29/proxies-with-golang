package handler

import (
	"backend-dummy/internal/config"
	"backend-dummy/internal/model"
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "OK",
	})
}

func Echo(w http.ResponseWriter, r *http.Request) {
	response := model.EchoResponse{
		Instance: config.AppConfig.PORT,
		Method: r.Method,
		Path: r.URL.Path,
		Query: r.URL.RawQuery,
		RemoteAddr: r.RemoteAddr,
		Host: r.Host,
		Headers: r.Header.Clone(),
	}

	writeJSON(w, http.StatusOK, response)
}