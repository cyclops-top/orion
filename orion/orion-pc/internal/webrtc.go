package internal

import (
	"log"

	"github.com/pion/webrtc/v3"
)

type WebRTCClient struct {
	peerConnection *webrtc.PeerConnection
}

func NewWebRTCClient() *WebRTCClient {
	return &WebRTCClient{}
}

func (c *WebRTCClient) Init() error {
	log.Println("Initializing WebRTC PeerConnection...")
	// TODO: Setup ICE servers, DataChannel, etc.
	return nil
}
