package service

import (
	"github.com/stc-orion/orion/orion-server/internal/infra"
	"testing"
)

func TestRegisterDevice(t *testing.T) {
	repo := infra.NewMemoryDeviceRepository()
	svc := NewSignalingService(repo)

	err := svc.RegisterDevice("test-device", "secret123")
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	device, err := repo.FindByID("test-device")
	if err != nil {
		t.Fatalf("Device not found in repo: %v", err)
	}

	if device.Secret != "secret123" {
		t.Errorf("Expected secret123, got %s", device.Secret)
	}
}
