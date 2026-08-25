package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"media-transcoding/internal/service"
)

type Handler struct{ Service *service.Service }

func (h Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("POST /jobs", h.submit)
	mux.HandleFunc("GET /jobs/", h.get)
	return mux
}

func (h Handler) submit(w http.ResponseWriter, r *http.Request) {
	var input struct{ ID, Source, Profile string }
	if json.NewDecoder(r.Body).Decode(&input) != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	job, err := h.Service.Submit(input.ID, input.Source, input.Profile)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(job)
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	job, err := h.Service.Get(strings.TrimPrefix(r.URL.Path, "/jobs/"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(job)
}
