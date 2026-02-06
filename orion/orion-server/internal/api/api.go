package api

import (
	"encoding/json"
	"github.com/stc-orion/orion/orion-server/internal/domain"
	"github.com/stc-orion/orion/orion-server/internal/service"
	"net/http"
)

type APIHandler struct {
	signalingService *service.SignalingService
}

func NewAPIHandler(s *service.SignalingService) *APIHandler {
	return &APIHandler{signalingService: s}
}

func (h *APIHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.signalingService.RegisterDevice(req.ID, req.Secret); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *APIHandler) Signal(w http.ResponseWriter, r *http.Request) {
	var msg domain.SignalingMessage
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.signalingService.ForwardSignaling(msg); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}
