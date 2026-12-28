package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	dataDir := getEnv("RISTO_DATA_DIR", "data")
	wwwDir := getEnv("RISTO_WWW_DIR", "www")
	addr := getEnv("RISTO_ADDR", "0.0.0.0:8080")

	store := NewStore(dataDir)
	handler := NewHTTPHandler(store, wwwDir)

	// No WriteTimeout: MCP responses can be long-lived SSE streams.
	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}

	log.Printf("risto listening on %s (data: %s, www: %s, mcp: /mcp)", addr, dataDir, wwwDir)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
