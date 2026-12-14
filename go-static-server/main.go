// an entry point to the project
package main

import (
  "net/http"
  "errors"
  "log"
  "net"
  "github.com/URKhan551-cmd/go-static-server/internal/server"
)

func main(){
  srv, err := server.New(server.Config{
    Addr: ":3001",
    PublicDir: "public",
  })
  
if err != nil {
  log.Fatal(err)
}
  
  listener, err := net.Listen("tcp", srv.Addr)
  if err != nil {
    log.Fatal(err)
  }

  log.Printf("Server listening on %s", listener.Addr())

  if err := srv.Serve(listener); err != nil && 
  !errors.Is(err, http.ErrServerClosed){
    log.Fatal(err)
  }
  
}

// I deliberately used net.Listen and srv.Serve instead of simply writing http.ListenAndServe.
// Because it exposes two distinct operations.
 // net.Listen
// listener, err := net.Listen("tcp", srv.Addr)

// This creates a network listener.

// The arguments are:
// net.Listen(network, address)
// In our case:
// network: tcp
// address: :3001

// The listener binds to port 3001 on the available network interfaces.
// If another process is already using that port, net.Listen returns an error.
// We check that error before continuing.

// B. srv.Serve
// srv.Serve(listener)

// This takes an existing listener and begins accepting connections and serving HTTP requests.

// This is a useful architectural distinction:
// net.Listen()
//     ↓
// Create and bind listening socket
//     ↓
// http.Server.Serve()
//     ↓
// Accept connections and serve HTTP

// The convenience function:
// http.ListenAndServe(":3001", handler)

// combines these operations for you.

// Why is there a pointer to http.Server?
// Our constructor returns:
// *http.Server

// This is a pointer to the server struct.

// A pointer gives us access to the same server instance without copying the entire struct.

// It also allows us to call methods such as:
// srv.Serve(listener)
// srv.Shutdown(ctx)

// The HTTP server has mutable lifecycle state, so working with the same server instance is important.

// What is http.ErrServerClosed?
// if err := srv.Serve(listener); err != nil &&
//     !errors.Is(err, http.ErrServerClosed) {

// When a server is shut down normally, Serve returns http.ErrServerClosed.

// That isn't an unexpected failure.

// We distinguish normal shutdown from actual server errors.

// We'll implement graceful shutdown later, using OS signals and context.Context.

