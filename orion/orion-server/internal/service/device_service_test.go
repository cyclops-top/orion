package service

import (
	"testing"

	"github.com/stc-orion/orion/orion-server/internal/infra"
)

func TestDeviceService_Register(t *testing.T) {
	repo := infra.NewMemoryDeviceRepository()
	s := NewDeviceService(repo)

	err := s.Register("test-device", "secret123")
	if err != nil {
		t.Errorf("Register failed: %v", err)
	}

	device, err := repo.FindByID("test-device")
	if err != nil {
		t.Errorf("FindByID failed: %v", err)
	}

	if device.Secret != "secret123" {
		t.Errorf("Expected secret123, got %s", device.Secret)
	}
}
