package main

import (
	"log"
	"os"

	"github.com/docklet/docklet/internal/agent"
)

func main() {
	hubAddr := os.Getenv("DOCKLET_HUB_ADDR")
	if hubAddr == "" {
		hubAddr = "localhost:50051"
	}

	a := agent.NewAgent(hubAddr)
	if err := a.Start(); err != nil {
		log.Fatalf("Agent failed: %v", err)
	}
}
