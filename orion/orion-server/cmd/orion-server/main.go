package main

import (
	"fmt"
	"github.com/stc-orion/orion/orion-server/internal/api"
	"github.com/stc-orion/orion/orion-server/internal/infra"
	"github.com/stc-orion/orion/orion-server/internal/service"
	"github.com/stc-orion/orion/orion-server/internal/turn"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	turnPort := 3478

	// Dependency Injection (Manual for now, can use Wire later)
	repo := infra.NewMemoryDeviceRepository()
	svc := service.NewSignalingService(repo)
	handler := api.NewAPIHandler(svc)

	// Start TURN server
	turnServer := turn.NewTURNServer(turnPort)
	go func() {
		if err := turnServer.Start(); err != nil {
			log.Printf("TURN server error: %v", err)
		}
	}()

	// Routes
	http.HandleFunc("/register", handler.Register)
	http.HandleFunc("/signal", handler.Signal)

	fmt.Printf("Orion Server starting on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
