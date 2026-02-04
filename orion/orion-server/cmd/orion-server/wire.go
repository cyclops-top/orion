//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/stc-orion/orion/orion-server/internal/api"
	"github.com/stc-orion/orion/orion-server/internal/service"
	"github.com/stc-orion/orion/orion-server/internal/turn"
)

func InitializeServer() (*Server, error) {
	wire.Build(
		service.NewSignalingService,
		turn.NewTURNService,
		api.NewAPI,
		wire.Struct(new(Server), "*"),
	)
	return &Server{}, nil
}
