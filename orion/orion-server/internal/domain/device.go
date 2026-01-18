package domain

// Device represents a registered device
type Device struct {
    ID       string
    Secret   string
    LastSeen int64
}

// DeviceRepository is an interface for device storage
type DeviceRepository interface {
    // Define repository methods here
}
