package infra

import (
	"sync"
	"time"

	"github.com/user/orion-server/internal/domain"
)

// MemoryDeviceRepository is an in-memory implementation of DeviceRepository.
type MemoryDeviceRepository struct {
	devices map[string]*domain.Device
	mu      sync.RWMutex
}

// NewMemoryDeviceRepository creates a new MemoryDeviceRepository.
func NewMemoryDeviceRepository() *MemoryDeviceRepository {
	return &MemoryDeviceRepository{
		devices: make(map[string]*domain.Device),
	}
}

// Add adds a new device to the repository.
func (r *MemoryDeviceRepository) Add(device *domain.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.devices[device.ID] = device
	return nil
}

// Get retrieves a device from the repository by its ID.
func (r *MemoryDeviceRepository) Get(id string) (*domain.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if device, ok := r.devices[id]; ok {
		return device, nil
	}
	return nil, nil // Consider returning an error for not found
}

// Remove removes a device from the repository.
func (r *MemoryDeviceRepository) Remove(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.devices, id)
	return nil
}

// GetAll returns all devices in the repository.
func (r *MemoryDeviceRepository) GetAll() ([]*domain.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var devices []*domain.Device
	for _, device := range r.devices {
		devices = append(devices, device)
	}
	return devices, nil
}
