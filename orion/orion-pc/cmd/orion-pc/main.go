package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/stc-orion/orion/orion-pc/internal"
)

func main() {
	deviceID := flag.String("id", "", "Remote Device ID")
	secret := flag.String("secret", "", "Connection Secret")
	localPort := flag.Int("port", 5555, "Local ADB Port")
	serverURL := flag.String("server", "http://localhost:8080", "Signaling Server URL")

	flag.Parse()

	if *deviceID == "" || *secret == "" {
		log.Fatal("Device ID and Secret are required")
	}

	fmt.Printf("Starting Orion PC Client...\n")
	fmt.Printf("Connecting to Device: %s\n", *deviceID)
	fmt.Printf("Local Port: %d\n", *localPort)
	fmt.Printf("Server: %s\n", *serverURL)

	rtc := internal.NewWebRTCClient()
	if err := rtc.Init(); err != nil {
		log.Fatalf("Failed to init WebRTC: %v", err)
	}

	proxy := internal.NewTCPProxy(*localPort)
	if err := proxy.Start(); err != nil {
		log.Fatalf("Failed to start proxy: %v", err)
	}
}
