//go:build wireinject
// +build wireinject

package main

import (
    "github.com/google/wire"
    "orion-server/internal/api"
    "orion-server/internal/infra"
    "orion-server/internal/service"
    "orion-server/internal/turn"
)

// App struct holds the application's dependencies
type App struct {
    HttpServer *api.HttpServer
    TurnServer *turn.TurnServer
}

// InitializeApp initializes the application's components
func InitializeApp() (*App, error) {
    wire.Build(
        infra.ProviderSet,
        service.ProviderSet,
        api.ProviderSet,
        turn.ProviderSet,
        wire.Struct(new(App), "*"),
    )
    return nil, nil
}
