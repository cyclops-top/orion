package api

import (
	"github.com/google/wire"
	"net/http"
)

var ProviderSet = wire.NewSet(NewHttpServer)

type HttpServer struct {
	// Add dependencies here
}

func NewHttpServer() *HttpServer {
	return &HttpServer{}
}

func (s *HttpServer) Start() {
	// Start the server
	http.ListenAndServe(":8080", nil)
}
