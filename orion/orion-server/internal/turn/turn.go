package turn

import "fmt"

type TURNServer struct {
	Port int
}

func NewTURNServer(port int) *TURNServer {
	return &TURNServer{Port: port}
}

func (s *TURNServer) Start() error {
	fmt.Printf("Starting placeholder TURN server on port %d\n", s.Port)
	return nil
}
