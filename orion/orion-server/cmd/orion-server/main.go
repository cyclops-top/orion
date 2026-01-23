package main

import (
	"fmt"
	"net/http"
	"orion-server/internal/api"
	"orion-server/internal/turn"
)

// App is the main application struct.
type App struct {
	HttpServer *api.HttpServer
	TurnServer *turn.TurnServer
}

func main() {
	// This will be replaced by the wire-generated code
	app, err := InitializeApp()
	if err != nil {
		fmt.Printf("Error initializing app: %s\n", err)
		return
	}

	// Basic HTTP server setup
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Orion Server is running!")
	})

	fmt.Println("Starting Orion Server on :8080")
	go app.HttpServer.Start()
	app.TurnServer.Start()
}
