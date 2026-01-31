package domain

import "time"

type Device struct {
	ID       string
	Secret   string
	LastSeen time.Time
}

type SignalingMessage struct {
	Type string `json:"type"`
	Data string `json:"data"`
	From string `json:"from"`
	To   string `json:"to"`
}

type DeviceRepository interface {
	Save(device *Device) error
	FindByID(id string) (*Device, error)
	Delete(id string) error
	ListAll() ([]*Device, error)
}

type MessageRepository interface {
	Push(deviceID string, msg *SignalingMessage) error
	PopAll(deviceID string) ([]*SignalingMessage, error)
}
