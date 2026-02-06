package main

// ADBPacket represents a basic ADB packet structure.
type ADBPacket struct {
	Command uint32
	Arg0    uint32
	Arg1    uint32
	DataLen uint32
	DataCheck uint32
	Magic   uint32
	Data    []byte
}

// Message is the high-level message type for the PC-to-Android communication.
type Message struct {
	Type string `json:"type"` // "adb", "control", "heartbeat"
	Payload []byte `json:"payload"`
}
