package agent

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/docklet/docklet/pkg/protocol"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Agent struct {
	HubAddress string
	NodeID     string
	Hostname   string
}

func NewAgent(hubAddress string) *Agent {
	hostname, _ := os.Hostname()
	return &Agent{
		HubAddress: hubAddress,
		NodeID:     uuid.New().String(),
		Hostname:   hostname,
	}
}

func (a *Agent) Start() error {
	log.Printf("Connecting to Hub at %s", a.HubAddress)
	conn, err := grpc.Dial(a.HubAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	client := protocol.NewDockletServiceClient(conn)

	// Retry loop for connection
	for {
		err := a.connect(client)
		if err != nil {
			log.Printf("Disconnected from Hub: %v", err)
		} else {
			log.Printf("Disconnected from Hub (graceful)")
		}
		log.Println("Retrying in 5s...")
		time.Sleep(5 * time.Second)
	}
}

func (a *Agent) connect(client protocol.DockletServiceClient) error {
	stream, err := client.Stream(context.Background())
	if err != nil {
		return err
	}

	log.Printf("Connected to Hub. Sending Handshake (NodeID=%s)...", a.NodeID)
	err = stream.Send(&protocol.Envelope{
		Payload: &protocol.Envelope_Handshake{
			Handshake: &protocol.Handshake{
				NodeId:    a.NodeID,
				Hostname:  a.Hostname,
				Version:   "0.1.0",
				MachineId: "machine-id-placeholder",
			},
		},
	})
	if err != nil {
		return err
	}

	// Wait for HandshakeAck
	msg, err := stream.Recv()
	if err != nil {
		return err
	}

	ack := msg.GetHandshakeAck()
	if ack == nil || !ack.Success {
		return fmt.Errorf("handshake failed: %s", ack.GetErrorMessage())
	}
	log.Printf("Handshake successful!")

	// Start heartbeat routine
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if err := stream.Send(&protocol.Envelope{
				Payload: &protocol.Envelope_Heartbeat{
					Heartbeat: &protocol.Heartbeat{
						Timestamp: time.Now().Unix(),
					},
				},
			}); err != nil {
				log.Printf("Failed to send heartbeat: %v", err)
				return
			}
		}
	}()

	// Read loop
	for {
		in, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		if cmd := in.GetCommand(); cmd != nil {
			log.Printf("Received command: %s", cmd.Type)
			// Handle command (TODO)
		}
	}
}
