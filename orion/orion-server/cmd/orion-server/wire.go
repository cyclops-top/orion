//go:build wireinject
// +build wireinject

package main

import (
	"orion-server/internal/api"
	"orion-server/internal/infra"
	"orion-server/internal/service"
	"orion-server/internal/turn"

	"github.com/google/wire"
)

type App struct {
}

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
