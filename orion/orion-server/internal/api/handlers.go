package api

import "github.com/google/wire"

// HttpServer struct
type HttpServer struct{}

// NewHttpServer creates a new HttpServer
func NewHttpServer() *HttpServer {
    return &HttpServer{}
}

// ProviderSet for API layer
var ProviderSet = wire.NewSet(NewHttpServer)
