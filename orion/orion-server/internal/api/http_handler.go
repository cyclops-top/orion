package api

import (
	"encoding/json"
	"net/http"

	"github.com/google/wire"
	"github.com/stc-orion/orion/orion-server/internal/domain"
	"github.com/stc-orion/orion/orion-server/internal/service"
)

var ProviderSet = wire.NewSet(NewHttpServer)

type HttpServer struct {
	deviceService    *service.DeviceService
	signalingService *service.SignalingService
}

func NewHttpServer(deviceService *service.DeviceService, signalingService *service.SignalingService) *HttpServer {
	return &HttpServer{
		deviceService:    deviceService,
		signalingService: signalingService,
	}
}

func (s *HttpServer) RegisterHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/register", s.handleRegister)
	mux.HandleFunc("/send", s.handleSend)
	mux.HandleFunc("/poll", s.handlePoll)
}

func (s *HttpServer) handleRegister(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	secret := r.URL.Query().Get("secret")
	if id == "" || secret == "" {
		http.Error(w, "missing id or secret", http.StatusBadRequest)
		return
	}
	if err := s.deviceService.Register(id, secret); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *HttpServer) handleSend(w http.ResponseWriter, r *http.Request) {
	secret := r.Header.Get("X-Orion-Secret")
	var msg domain.SignalingMessage
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.signalingService.Send(msg.From, secret, msg.To, &msg); err != nil {
		http.Error(w, "unauthorized or failed to send", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *HttpServer) handlePoll(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	secret := r.URL.Query().Get("secret")
	msgs, err := s.signalingService.Poll(id, secret)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	json.NewEncoder(w).Encode(msgs)
}
