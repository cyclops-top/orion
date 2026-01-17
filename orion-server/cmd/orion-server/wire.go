//go:build wireinject
// +build wireinject

package main

import "github.com/google/wire"

func InitializeApp() (*App, error) {
	wire.Build(
		// infra.ProviderSet,
		// service.ProviderSet,
		// api.ProviderSet,
		wire.Struct(new(App), "*"),
	)
	return nil, nil
}
