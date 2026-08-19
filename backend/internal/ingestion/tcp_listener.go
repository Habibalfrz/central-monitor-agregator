package ingestion

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"sistem-icu-backend/internal/models"
	"sistem-icu-backend/internal/parser"
)

// MainEventBus represents the channel used to publish parsed models.
type MainEventBus struct {
	Numerics  chan models.Numeric
	Waveforms chan models.Waveform
}

// TCPListener handles accepting incoming TCP connections and ingesting their data.
type TCPListener struct {
	Port     int
	EventBus MainEventBus
}

// Start begins listening on the specified TCP port.
// It blocks until the context is canceled or a fatal error occurs.
func (l *TCPListener) Start(ctx context.Context) error {
	address := fmt.Sprintf(":%d", l.Port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("failed to start TCP listener on %s: %w", address, err)
	}
	defer listener.Close()

	log.Printf("TCP Listener started on %s", address)

	// Channel to signal when Accept returns
	connChan := make(chan net.Conn)
	errChan := make(chan error)

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case errChan <- err:
				case <-ctx.Done():
				}
				return
			}
			select {
			case connChan <- conn:
			case <-ctx.Done():
				conn.Close()
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutting down TCP listener...")
			return nil
		case err := <-errChan:
			// If it's a closed network connection error after we initiated shutdown, ignore it
			select {
			case <-ctx.Done():
				return nil
			default:
				return fmt.Errorf("error accepting connection: %w", err)
			}
		case conn := <-connChan:
			go l.handleConnection(ctx, conn)
		}
	}
}

// handleConnection reads data from the connection, parses it, and publishes it.
func (l *TCPListener) handleConnection(ctx context.Context, conn net.Conn) {
	remoteAddr := conn.RemoteAddr().String()
	log.Printf("New connection accepted from %s", remoteAddr)
	defer func() {
		log.Printf("Connection closed: %s", remoteAddr)
		conn.Close()
	}()

	// Instantiate one parser per connection as noted in Task 2 review
	// to avoid concurrent access issues with the DummyParser's random generator.
	// We use the remote address as a simulated BedID/PatientID for now.
	p := parser.NewDummyParser(remoteAddr, fmt.Sprintf("pat-%s", remoteAddr))

	buffer := make([]byte, 4096)

	for {
		// Periodically check if we need to shut down
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Set a read deadline so we don't block forever and can check ctx.Done()
		conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		n, err := conn.Read(buffer)

		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			// EOF or other network errors usually mean connection closed
			if err.Error() != "EOF" {
				log.Printf("Error reading from connection %s: %v", remoteAddr, err)
			}
			return
		}

		if n > 0 {
			// Parse the raw bytes
			result, err := p.Parse(buffer[:n])
			if err != nil {
				log.Printf("Error parsing data from %s: %v", remoteAddr, err)
				continue
			}

			// Publish to Main Event Bus
			for _, numeric := range result.Numerics {
				select {
				case l.EventBus.Numerics <- numeric:
				case <-ctx.Done():
					return
				default:
					log.Printf("Warning: Numerics channel full, dropping data from %s", remoteAddr)
				}
			}

			for _, waveform := range result.Waveforms {
				select {
				case l.EventBus.Waveforms <- waveform:
				case <-ctx.Done():
					return
				default:
					log.Printf("Warning: Waveforms channel full, dropping data from %s", remoteAddr)
				}
			}
		}
	}
}
