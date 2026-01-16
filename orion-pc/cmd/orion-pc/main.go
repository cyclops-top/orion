package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/pion/webrtc/v3"
)

func main() {
	deviceID := flag.String("id", "", "Device ID to connect to")
	secret := flag.String("secret", "", "Connection secret")
	flag.Parse()

	if *deviceID == "" || *secret == "" {
		log.Fatal("Device ID and secret are required")
	}

	fmt.Printf("Connecting to device %s...\n", *deviceID)

	// TODO: Implement WebRTC connection logic
	// 1. Create a new PeerConnection
	// 2. Register with the signaling server
	// 3. Create a DataChannel
	// 4. Handle ICE candidates and SDP exchange
	// 5. Set up local TCP listener to forward to DataChannel

	// Example of creating a PeerConnection (requires pion/webrtc)
	_, err := webrtc.NewPeerConnection(webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create PeerConnection: %v", err)
	}

	fmt.Println("PeerConnection created. Waiting for signaling logic...")

	// Block main thread to keep the application running
	select {}
}
