package main

import (
	"log"
	"net"

	"github.com/docklet/docklet/internal/hub"
	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	hubServer := hub.NewHubServer()
	hubServer.Register(s)

	log.Printf("Docklet Hub listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
