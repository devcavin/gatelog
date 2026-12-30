package server

import "net/http"

func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", root)
	mux.HandleFunc("GET /health/live", live)

	return mux
}

func root(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, `{"name":"gatelog","description":"Visitor management for front desks"}`)
}

func live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, `{"status":"live"}`)
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body + "\n"))
}
