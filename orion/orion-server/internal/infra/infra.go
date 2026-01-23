package infra

import (
	"github.com/google/wire"
	"orion-server/internal/domain"
	"sync"
)

var ProviderSet = wire.NewSet(NewMemoryRepository)

// MemoryRepository is an in-memory implementation of DeviceRepository.
type MemoryRepository struct {
	devices map[string]*domain.Device
	mu      sync.RWMutex
}

func NewMemoryRepository() domain.DeviceRepository {
	return &MemoryRepository{
		devices: make(map[string]*domain.Device),
	}
}

func (r *MemoryRepository) Register(device *domain.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.devices[device.ID] = device
	return nil
}

func (r *MemoryRepository) Get(id string) (*domain.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if device, ok := r.devices[id]; ok {
		return device, nil
	}
	return nil, nil // Should return a proper error
}
