package infra

import (
	"errors"
	"github.com/stc-orion/orion/orion-server/internal/domain"
	"sync"
)

type MemoryDeviceRepository struct {
	devices map[string]*domain.Device
	mu      sync.RWMutex
}

func NewMemoryDeviceRepository() *MemoryDeviceRepository {
	return &MemoryDeviceRepository{
		devices: make(map[string]*domain.Device),
	}
}

func (r *MemoryDeviceRepository) Save(device *domain.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.devices[device.ID] = device
	return nil
}

func (r *MemoryDeviceRepository) FindByID(id string) (*domain.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	device, ok := r.devices[id]
	if !ok {
		return nil, errors.New("device not found")
	}
	return device, nil
}

func (r *MemoryDeviceRepository) List() ([]*domain.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*domain.Device, 0, len(r.devices))
	for _, d := range r.devices {
		list = append(list, d)
	}
	return list, nil
}
