package internal

import (
	"fmt"
	"log"
	"net"
)

type TCPProxy struct {
	Port int
}

func NewTCPProxy(port int) *TCPProxy {
	return &TCPProxy{Port: port}
}

func (p *TCPProxy) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", p.Port))
	if err != nil {
		return err
	}
	log.Printf("Listening for ADB connections on %s", listener.Addr().String())

	// TODO: Handle connections and forward to WebRTC DataChannel
	return nil
}
