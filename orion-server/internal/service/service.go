package service

import (
	"time"

	"github.com/user/orion-server/internal/domain"
)

// DeviceService provides business logic for managing devices.
type DeviceService struct {
	repo domain.DeviceRepository
}

// NewDeviceService creates a new DeviceService.
func NewDeviceService(repo domain.DeviceRepository) *DeviceService {
	return &DeviceService{repo: repo}
}

// RegisterDevice registers a new device or updates an existing one.
func (s *DeviceService) RegisterDevice(id, secret string) (*domain.Device, error) {
	device, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}

	if device == nil {
		device = &domain.Device{
			ID:           id,
			Secret:       secret,
			LastSeen:     time.Now(),
			MessageQueue: make(chan domain.Message, 10),
		}
		if err := s.repo.Add(device); err != nil {
			return nil, err
		}
	} else {
		device.Secret = secret
		device.LastSeen = time.Now()
	}

	return device, nil
}

// GetDevice retrieves a device by its ID.
func (s *DeviceService) GetDevice(id string) (*domain.Device, error) {
	return s.repo.Get(id)
}
