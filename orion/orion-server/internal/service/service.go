package service

import (
	"errors"
	"github.com/stc-orion/orion/orion-server/internal/domain"
)

type SignalingService struct {
	repo domain.DeviceRepository
}

func NewSignalingService(repo domain.DeviceRepository) *SignalingService {
	return &SignalingService{repo: repo}
}

func (s *SignalingService) RegisterDevice(id, secret string) error {
	device := &domain.Device{
		ID:     id,
		Secret: secret,
		Status: "online",
	}
	return s.repo.Save(device)
}

func (s *SignalingService) ForwardSignaling(msg domain.SignalingMessage) error {
	// TODO: Implement real-time signal forwarding using WebSockets or a Push service.
	// Currently, this only verifies that the target device exists.
	_, err := s.repo.FindByID(msg.TargetID)
	if err != nil {
		return errors.New("target device not found")
	}
	// Logic to forward msg.Data to TargetID
	return nil
}
