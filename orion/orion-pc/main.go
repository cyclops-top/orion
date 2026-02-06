package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	id := flag.String("id", "", "Remote device ID")
	secret := flag.String("secret", "", "Connection secret")
	port := flag.Int("port", 5555, "Local ADB port")
	serverURL := flag.String("server", "http://localhost:8080", "Signaling server URL")

	flag.Parse()

	if *id == "" {
		fmt.Println("Error: remote device ID is required")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("Orion PC starting...\n")
	fmt.Printf("Target Device: %s\n", *id)
	fmt.Printf("Secret: %s\n", *secret)
	fmt.Printf("Local ADB Port: %d\n", *port)
	fmt.Printf("Signaling Server: %s\n", *serverURL)

	client, err := NewWebRTCClient()
	if err != nil {
		log.Fatal(err)
	}

	offer, err := client.CreateOffer()
	if err != nil {
		log.Fatal(err)
	}

	// Safely print a preview of the SDP
	sdpPreview := offer.SDP
	if len(sdpPreview) > 50 {
		sdpPreview = sdpPreview[:50] + "..."
	}
	fmt.Printf("Created WebRTC Offer: %s\n", sdpPreview)

	// In a real implementation, we would send this offer to the signaling server
	// and wait for an answer.

	fmt.Println("Waiting for connection... (Skeleton only)")
}
