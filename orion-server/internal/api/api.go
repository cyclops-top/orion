package api

import (
	"encoding/json"
	"net/http"

	"github.com/user/orion-server/internal/service"
)

// Server is the HTTP server for the Orion application.
type Server struct {
	deviceService *service.DeviceService
}

// NewServer creates a new Server.
func NewServer(deviceService *service.DeviceService) *Server {
	return &Server{deviceService: deviceService}
}

// RegisterRoutes registers the HTTP routes for the server.
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/register", s.handleRegister)
	mux.HandleFunc("/send", s.handleSend)
	mux.HandleFunc("/poll", s.handlePoll)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement registration logic
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleSend(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement send logic
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handlePoll(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement poll logic
	w.WriteHeader(http.StatusOK)
}
