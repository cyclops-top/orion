package domain

// Device represents a connected device.
type Device struct {
	ID       string
	Secret   string
	LastSeen int64
}

// Message represents a signaling message.
type Message struct {
	Type string `json:"type"`
	Data string `json:"data"`
	From string `json:"from"`
	To   string `json:"to"`
}

// DeviceRepository is an interface for storing device information.
type DeviceRepository interface {
	Register(device *Device) error
	Get(id string) (*Device, error)
}
