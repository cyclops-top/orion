//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"orion-server/internal/api"
	"orion-server/internal/infra"
	"orion-server/internal/service"
)

// InitializeApp initializes the application.
func InitializeApp() (*App, error) {
	wire.Build(
		infra.ProviderSet,
		service.ProviderSet,
		api.ProviderSet,
		wire.Struct(new(App), "*"),
	)
	return nil, nil
}
