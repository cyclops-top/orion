package service

import (
	"time"

	"github.com/google/wire"
	"github.com/stc-orion/orion/orion-server/internal/domain"
)

var ProviderSet = wire.NewSet(NewDeviceService, NewSignalingService)

type DeviceService struct {
	repo domain.DeviceRepository
}

func NewDeviceService(repo domain.DeviceRepository) *DeviceService {
	return &DeviceService{repo: repo}
}

func (s *DeviceService) Register(id, secret string) error {
	device := &domain.Device{
		ID:       id,
		Secret:   secret,
		LastSeen: time.Now(),
	}
	return s.repo.Save(device)
}

type SignalingService struct {
	deviceRepo  domain.DeviceRepository
	messageRepo domain.MessageRepository
}

func NewSignalingService(deviceRepo domain.DeviceRepository, messageRepo domain.MessageRepository) *SignalingService {
	return &SignalingService{
		deviceRepo:  deviceRepo,
		messageRepo: messageRepo,
	}
}

func (s *SignalingService) Send(fromID, secret, toID string, msg *domain.SignalingMessage) error {
	// Verify sender
	device, err := s.deviceRepo.FindByID(fromID)
	if err != nil || device.Secret != secret {
		return err // Or unauthorized error
	}

	return s.messageRepo.Push(toID, msg)
}

func (s *SignalingService) Poll(id, secret string) ([]*domain.SignalingMessage, error) {
	// Verify receiver
	device, err := s.deviceRepo.FindByID(id)
	if err != nil || device.Secret != secret {
		return nil, err
	}

	return s.messageRepo.PopAll(id)
}
