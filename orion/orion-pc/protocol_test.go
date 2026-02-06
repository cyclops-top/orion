package main

import "testing"

func TestADBPacketStructure(t *testing.T) {
	packet := ADBPacket{
		Command: 0x4e584e43, // CNXN
		Arg0:    0x01000000,
		Arg1:    4096,
		Data:    []byte("host::\x00"),
	}

	if packet.Command != 0x4e584e43 {
		t.Errorf("Expected command 0x4e584e43, got %x", packet.Command)
	}
}
