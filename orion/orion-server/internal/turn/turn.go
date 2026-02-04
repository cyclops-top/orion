package turn

import (
	"log"

	"github.com/stc-orion/orion/orion-server/internal/domain"
)

type turnService struct {
}

func NewTURNService() domain.TURNService {
	return &turnService{}
}

func (s *turnService) Start() error {
	log.Println("Starting TURN service...")
	return nil
}
