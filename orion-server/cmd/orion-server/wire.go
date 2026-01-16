//+build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/user/orion-server/internal/api"
	"github.com/user/orion-server/internal/domain"
	"github.com/user/orion-server/internal/infra"
	"github.com/user/orion-server/internal/service"
	"github.com/user/orion-server/internal/turn"
)

func InitializeApp() (*App, error) {
	wire.Build(
		infra.NewMemoryDeviceRepository,
		wire.Bind(new(domain.DeviceRepository), new(*infra.MemoryDeviceRepository)),
		service.NewDeviceService,
		api.NewServer,
		turn.NewTurnServer,
		wire.Struct(new(App), "*"),
	)
	return nil, nil
}
