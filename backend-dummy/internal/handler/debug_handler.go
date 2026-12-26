package handler

import (
	"backend-dummy/internal/config"
	"backend-dummy/internal/model"
	"backend-dummy/pkg/response"
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	response.JSONSuccess(w, r, http.StatusOK, "OK", map[string]string{
		"status": "OK",
	})
}

func Echo(w http.ResponseWriter, r *http.Request) {
	payload := model.EchoResponse{
		Instance:   config.AppConfig.PORT,
		Method:     r.Method,
		Path:       r.URL.Path,
		Query:      r.URL.RawQuery,
		RemoteAddr: r.RemoteAddr,
		Host:       r.Host,
		Headers:    r.Header.Clone(),
	}

	response.JSONSuccess(w, r, http.StatusOK, "OK", payload)
}
