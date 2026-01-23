package hub

import (
	"fmt"
	"io"
	"log"
	"sync"

	"github.com/docklet/docklet/pkg/protocol"
	"google.golang.org/grpc"
)

type HubServer struct {
	protocol.UnimplementedDockletServiceServer
	mu     sync.RWMutex
	// agents stores the active streams.
	// TODO: Wrap protocol.DockletService_StreamServer in a struct with a mutex
	// to ensure thread-safe concurrent sending of commands.
	agents map[string]protocol.DockletService_StreamServer // NodeID -> Stream
}

func NewHubServer() *HubServer {
	return &HubServer{
		agents: make(map[string]protocol.DockletService_StreamServer),
	}
}

func (s *HubServer) Stream(stream protocol.DockletService_StreamServer) error {
	// First message must be Handshake
	msg, err := stream.Recv()
	if err != nil {
		return err
	}

	handshake := msg.GetHandshake()
	if handshake == nil {
		return fmt.Errorf("expected handshake as first message")
	}

	nodeID := handshake.NodeId
	log.Printf("Agent connected: NodeID=%s, Hostname=%s", nodeID, handshake.Hostname)

	s.mu.Lock()
	s.agents[nodeID] = stream
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.agents, nodeID)
		s.mu.Unlock()
		log.Printf("Agent disconnected: NodeID=%s", nodeID)
	}()

	// Send HandshakeAck
	err = stream.Send(&protocol.Envelope{
		Payload: &protocol.Envelope_HandshakeAck{
			HandshakeAck: &protocol.HandshakeAck{
				Success: true,
			},
		},
	})
	if err != nil {
		return err
	}

	// Loop to receive messages
	for {
		in, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		// Handle other messages like Heartbeat or Response
		if hb := in.GetHeartbeat(); hb != nil {
			// log.Printf("Heartbeat from %s", nodeID)
		} else if resp := in.GetResponse(); resp != nil {
			log.Printf("Response from %s: %v", nodeID, resp)
		}
	}
}

func (s *HubServer) Register(server *grpc.Server) {
	protocol.RegisterDockletServiceServer(server, s)
}
