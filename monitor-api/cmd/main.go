package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	log.Println("Starting server...")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
			log.Printf("health: encode response: %v", err)
		}
	})

	log.Fatal(http.ListenAndServe(":8080", mux))
}
