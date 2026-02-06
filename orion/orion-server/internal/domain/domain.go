package domain

import "time"

// Device represents a remote device that can be debugged via ADB.
type Device struct {
	ID        string    `json:"id"`
	Secret    string    `json:"secret"`
	Status    string    `json:"status"` // e.g., "online", "offline", "busy"
	LastSeen  time.Time `json:"last_seen"`
}

// SignalingMessage is used for WebRTC signaling (Offer, Answer, Candidate).
type SignalingMessage struct {
	Type     string `json:"type"`      // "offer", "answer", "candidate"
	TargetID string `json:"target_id"` // Remote device ID
	SourceID string `json:"source_id"` // Sender ID
	Data     string `json:"data"`      // SDF or ICE candidate
}

// DeviceRepository defines the interface for device data access.
type DeviceRepository interface {
	Save(device *Device) error
	FindByID(id string) (*Device, error)
	List() ([]*Device, error)
}
