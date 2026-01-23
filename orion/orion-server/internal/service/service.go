package service

import "github.com/google/wire"

var ProviderSet = wire.NewSet(NewSignalingService)

type SignalingService struct {
	// Add dependencies here
}

func NewSignalingService() *SignalingService {
	return &SignalingService{}
}
