package main

import (
	"fmt"
	"github.com/pion/webrtc/v3"
)

type WebRTCClient struct {
	peerConnection *webrtc.PeerConnection
	dataChannel    *webrtc.DataChannel
}

func NewWebRTCClient() (*WebRTCClient, error) {
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	pc, err := webrtc.NewPeerConnection(config)
	if err != nil {
		return nil, err
	}

	return &WebRTCClient{peerConnection: pc}, nil
}

func (c *WebRTCClient) CreateOffer() (webrtc.SessionDescription, error) {
	dc, err := c.peerConnection.CreateDataChannel("adb", nil)
	if err != nil {
		return webrtc.SessionDescription{}, err
	}
	c.dataChannel = dc

	dc.OnOpen(func() {
		fmt.Println("Data channel opened")
	})

	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		fmt.Printf("Received message: %s\n", string(msg.Data))
	})

	offer, err := c.peerConnection.CreateOffer(nil)
	if err != nil {
		return webrtc.SessionDescription{}, err
	}

	err = c.peerConnection.SetLocalDescription(offer)
	return offer, err
}

func (c *WebRTCClient) SetAnswer(answer webrtc.SessionDescription) error {
	return c.peerConnection.SetRemoteDescription(answer)
}
