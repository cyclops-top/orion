package main

import (
	"flag"
	"fmt"
	"log"
)

var (
	deviceID   string
	secret     string
	adbPort    int
	serverURL  string
)

func init() {
	flag.StringVar(&deviceID, "id", "", "Remote device ID")
	flag.StringVar(&secret, "secret", "", "Connection secret")
	flag.IntVar(&adbPort, "port", 5555, "Local ADB port")
	flag.StringVar(&serverURL, "server", "http://localhost:8080", "Signaling server URL")
}

func main() {
	flag.Parse()

	if deviceID == "" || secret == "" {
		log.Fatal("device id and secret are required")
	}

	fmt.Printf("Orion PC Client starting...\n")
	fmt.Printf("Connecting to device: %s\n", deviceID)
	fmt.Printf("Local ADB port: %d\n", adbPort)
	fmt.Printf("Signaling server: %s\n", serverURL)

	// TODO: Initialize WebRTC and Protocol
	select {}
}
