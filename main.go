package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"go-mock-server/internal/mockapi"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", mockapi.WithCORS(mockapi.HandleHealth))
	mux.HandleFunc("/api/videos/feed", mockapi.WithCORS(mockapi.HandleVideoFeed))
	mux.HandleFunc("/api/feed/videos", mockapi.WithCORS(mockapi.HandleVideoFeed))
	mux.HandleFunc("/api/videos/", mockapi.WithCORS(mockapi.HandleVideoDetail))

	addr := ":" + envOrDefault("PORT", "8080")
	log.Printf("mock server listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
