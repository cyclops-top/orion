package main

import (
	"github.com/user/orion-server/internal/api"
	"github.com/user/orion-server/internal/turn"
)

// App represents the main application.
type App struct {
	APIServer  *api.Server
	TurnServer *turn.TurnServer
}
