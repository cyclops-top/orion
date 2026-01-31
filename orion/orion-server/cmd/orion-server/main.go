package main

import (
	"log"
	"net/http"
	"os"

	"github.com/stc-orion/orion/orion-server/internal/api"
	"github.com/stc-orion/orion/orion-server/internal/turn"
)

type App struct {
	HttpServer *api.HttpServer
	TurnServer *turn.TurnServer
}

func main() {
	app, err := InitializeApp()
	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("ORION_HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	app.HttpServer.RegisterHandlers(mux)

	go func() {
		if err := app.TurnServer.Start(); err != nil {
			log.Printf("TURN server error: %v", err)
		}
	}()

	log.Printf("Starting HTTP server on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
