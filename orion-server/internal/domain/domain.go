package domain

import "time"

// Device represents a connected client.
type Device struct {
	ID           string
	Secret       string
	LastSeen     time.Time
	MessageQueue chan Message // In-memory queue for signaling messages
}

// Message represents a signaling message.
type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
	From string      `json:"from"`
	To   string      `json:"to"`
}

// DeviceRepository defines the interface for device storage.
type DeviceRepository interface {
	Add(device *Device) error
	Get(id string) (*Device, error)
	Remove(id string) error
	GetAll() ([]*Device, error)
}
