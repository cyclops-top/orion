package main

import (
	"log"
	"net/http"

	"github.com/stc-orion/orion/orion-server/internal/api"
	"github.com/stc-orion/orion/orion-server/internal/domain"
)

func main() {
	server, err := InitializeServer()
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	mux := http.NewServeMux()
	server.API.RegisterHandlers(mux)

	go func() {
		if err := server.TURN.Start(); err != nil {
			log.Printf("TURN service failed: %v", err)
		}
	}()

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("http server failed: %v", err)
	}
}

type Server struct {
	API  *api.API
	TURN domain.TURNService
}
