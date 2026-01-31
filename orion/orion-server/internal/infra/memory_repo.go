package infra

import (
	"errors"
	"sync"

	"github.com/google/wire"
	"github.com/stc-orion/orion/orion-server/internal/domain"
)

var ProviderSet = wire.NewSet(NewMemoryDeviceRepository, NewMemoryMessageRepository)

type MemoryDeviceRepository struct {
	devices sync.Map
}

func NewMemoryDeviceRepository() domain.DeviceRepository {
	return &MemoryDeviceRepository{}
}

func (r *MemoryDeviceRepository) Save(device *domain.Device) error {
	r.devices.Store(device.ID, device)
	return nil
}

func (r *MemoryDeviceRepository) FindByID(id string) (*domain.Device, error) {
	val, ok := r.devices.Load(id)
	if !ok {
		return nil, errors.New("device not found")
	}
	return val.(*domain.Device), nil
}

func (r *MemoryDeviceRepository) Delete(id string) error {
	r.devices.Delete(id)
	return nil
}

func (r *MemoryDeviceRepository) ListAll() ([]*domain.Device, error) {
	var devices []*domain.Device
	r.devices.Range(func(key, value interface{}) bool {
		devices = append(devices, value.(*domain.Device))
		return true
	})
	return devices, nil
}

type MemoryMessageRepository struct {
	messages sync.Map // map[string][]*domain.SignalingMessage
	mu       sync.Mutex
}

func NewMemoryMessageRepository() domain.MessageRepository {
	return &MemoryMessageRepository{}
}

func (r *MemoryMessageRepository) Push(deviceID string, msg *domain.SignalingMessage) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var msgs []*domain.SignalingMessage
	if val, ok := r.messages.Load(deviceID); ok {
		msgs = val.([]*domain.SignalingMessage)
	}
	msgs = append(msgs, msg)
	r.messages.Store(deviceID, msgs)
	return nil
}

func (r *MemoryMessageRepository) PopAll(deviceID string) ([]*domain.SignalingMessage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	val, ok := r.messages.Load(deviceID)
	if !ok {
		return []*domain.SignalingMessage{}, nil
	}
	r.messages.Delete(deviceID)
	return val.([]*domain.SignalingMessage), nil
}
