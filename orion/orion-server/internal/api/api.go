package api

import (
	"net/http"

	"github.com/stc-orion/orion/orion-server/internal/domain"
)

type API struct {
	signaling domain.SignalingService
}

func NewAPI(signaling domain.SignalingService) *API {
	return &API{
		signaling: signaling,
	}
}

func (a *API) RegisterHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/signaling", a.handleSignaling)
}

func (a *API) handleSignaling(w http.ResponseWriter, r *http.Request) {
	a.signaling.HandleSignaling()
	w.WriteHeader(http.StatusOK)
}
