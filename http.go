package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func NewHTTPHandler(store *Store, wwwDir string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /favorites.json", func(w http.ResponseWriter, _ *http.Request) {
		favs, err := store.GetFavorites()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(favs); err != nil {
			log.Printf("write favorites response: %v", err)
		}
	})

	listItems := func(w http.ResponseWriter, _ *http.Request) {
		items, err := store.GetItems()
		writeItems(w, items, err)
	}
	mux.HandleFunc("GET /items", listItems)
	mux.HandleFunc("GET /items/{$}", listItems) // trailing-slash variant

	mux.HandleFunc("POST /items/{name}", func(w http.ResponseWriter, r *http.Request) {
		items, err := store.AddItem(r.PathValue("name"))
		writeItems(w, items, err)
	})

	mux.HandleFunc("DELETE /items/{name}", func(w http.ResponseWriter, r *http.Request) {
		items, err := store.RemoveItem(r.PathValue("name"))
		writeItems(w, items, err)
	})

	mux.Handle("GET /", http.FileServer(http.Dir(wwwDir)))

	// /mcp bypasses the mux: a method-less pattern would conflict with "GET /".
	mcpServer := NewMCPServer(store)
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(_ *http.Request) *mcp.Server { return mcpServer },
		nil,
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mcp" {
			mcpHandler.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func writeItems(w http.ResponseWriter, items []string, err error) {
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrEmptyItem) {
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	if _, err := w.Write([]byte(strings.Join(items, "\n"))); err != nil {
		log.Printf("write items response: %v", err)
	}
}
