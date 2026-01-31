package turn

import (
	"github.com/google/wire"
	"github.com/stc-orion/orion/orion-server/internal/service"
)

var ProviderSet = wire.NewSet(NewTurnServer)

type TurnServer struct {
	deviceService *service.DeviceService
}

func NewTurnServer(deviceService *service.DeviceService) *TurnServer {
	return &TurnServer{
		deviceService: deviceService,
	}
}

func (s *TurnServer) Start() error {
	// Implementation using pion/turn
	return nil
}
