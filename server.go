package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"
)

//go:embed index.html
var page []byte

func newHandler(b bangs) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if strings.TrimSpace(q) == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		http.Redirect(w, r, b.resolve(q), http.StatusFound)
	})

	mux.HandleFunc("GET /api/resolve", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if strings.TrimSpace(q) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing q"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"url": b.resolve(q)})
	})

	// Browsers apply a redirect's own policy to the request that follows it,
	// so with this on the 302 the target site never sees where it came from.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "same-origin")
		mux.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // URLs keep their "&"
	enc.Encode(v)
}
