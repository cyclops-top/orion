package service

import (
    "github.com/google/wire"
    "orion-server/internal/domain"
)

// SignalingService interface
type SignalingService interface {
    // Define service methods here
}

// signalingServiceImpl implements SignalingService
type signalingServiceImpl struct {
    repo domain.DeviceRepository
}

// NewSignalingService creates a new SignalingService
func NewSignalingService(repo domain.DeviceRepository) SignalingService {
    return &signalingServiceImpl{repo: repo}
}

// ProviderSet for service layer
var ProviderSet = wire.NewSet(NewSignalingService)
