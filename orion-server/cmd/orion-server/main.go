package main

import (
	"log"
	"net/http"
)

func main() {
	app, err := InitializeApp()
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}

	mux := http.NewServeMux()
	app.APIServer.RegisterRoutes(mux)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
