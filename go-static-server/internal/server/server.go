package server

import (
	"net/http"
	"time"
)

type Config struct {
	addr string
	publicDir string
}

// A pointer to a configured HTTP server. return value
// An error if construction fails.        return value
func New(cfg Config) (*http.Server, error){
   handler, err :=  newStaticHandler(cfg.publicDir)
// Return errors explicitly instead of using exceptions for ordinary error handling.
   if err != nil {
	return nil, err
   }

   //ServeMux is an HTTP request multiplexer, also called a router.
// It decides which handler receives an incoming request based on its URL pattern.
   mux := http.NewServeMux()

   mux.Handle("/", handler)

   srv := &http.Server{
	Addr: cfg.addr,
	Handler : mux,
	ReadHeaderTimeout: 5 * time.Second,
	IdleTimeout: 60 * time.Second,
   }

   return srv, nil
}


// Field	            Meaning
// Addr	            Network address on which the server listens
// Handler	            The component that processes requests
// ReadHeaderTimeout	Maximum time allowed to read request headers
// IdleTimeout	        Maximum time an idle keep-alive connection remains open