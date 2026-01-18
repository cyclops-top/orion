package turn

import "github.com/google/wire"

// TurnServer struct
type TurnServer struct{}

// NewTurnServer creates a new TurnServer
func NewTurnServer() *TurnServer {
    return &TurnServer{}
}

// ProviderSet for TURN layer
var ProviderSet = wire.NewSet(NewTurnServer)
