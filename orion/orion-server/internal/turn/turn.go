package turn

import "github.com/google/wire"

var ProviderSet = wire.NewSet(NewTurnServer)

type TurnServer struct {
	// Add dependencies here
}

func NewTurnServer() *TurnServer {
	return &TurnServer{}
}

func (s *TurnServer) Start() {
	// Start the TURN server
}
