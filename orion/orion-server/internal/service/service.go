package service

import (
	"github.com/stc-orion/orion/orion-server/internal/domain"
)

type signalingService struct {
}

func NewSignalingService() domain.SignalingService {
	return &signalingService{}
}

func (s *signalingService) HandleSignaling() {
	// TODO: implement signaling logic
}
