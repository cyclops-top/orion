//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/stc-orion/orion/orion-server/internal/api"
	"github.com/stc-orion/orion/orion-server/internal/infra"
	"github.com/stc-orion/orion/orion-server/internal/service"
	"github.com/stc-orion/orion/orion-server/internal/turn"
)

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
