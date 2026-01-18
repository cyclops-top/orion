package infra

import (
    "github.com/google/wire"
    "orion-server/internal/domain"
)

// MemoryRepository is an in-memory implementation of DeviceRepository
type MemoryRepository struct{}

// NewMemoryRepository creates a new MemoryRepository
func NewMemoryRepository() domain.DeviceRepository {
    return &MemoryRepository{}
}

// ProviderSet for infrastructure layer
var ProviderSet = wire.NewSet(NewMemoryRepository)
