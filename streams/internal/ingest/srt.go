package ingest

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/haivision/srtgo"
	"github.com/rs/zerolog"
)

// SRTServer handles SRT stream ingestion
type SRTServer struct {
	port          int
	authSecret    string
	streamManager StreamManager
	logger        zerolog.Logger
	socket        *srtgo.SrtSocket
	activeStreams sync.Map // map[string]*SRTStream
	mu            sync.RWMutex
}

// SRTStream represents an active SRT stream
type SRTStream struct {
	StreamID       string
	StreamKey      string
	UserID         string
	Socket         *srtgo.SrtSocket
	StartTime      time.Time
	BytesReceived  int64
	PacketsReceived int64
	LastActivity   time.Time
	Latency        int // milliseconds
	Bandwidth      int64 // bytes per second
	PacketLoss     float64
	RTT            int // round trip time in milliseconds
	mu             sync.RWMutex
}

// NewSRTServer creates a new SRT server
func NewSRTServer(port int, authSecret string, streamManager StreamManager, logger zerolog.Logger) *SRTServer {
	return &SRTServer{
		port:          port,
		authSecret:    authSecret,
		streamManager: streamManager,
		logger:        logger,
	}
}

// Start starts the SRT server
func (ss *SRTServer) Start(ctx context.Context) error {
	fmt.Printf("[STREAMS-INGEST-SRT] Starting SRT server on port %d\n", ss.port)
	ss.logger.Info().Int("port", ss.port).Msg("Starting SRT server")

	// Initialize SRT library
	srtgo.InitSRT()
	defer srtgo.CleanupSRT()

	// Create SRT socket
	socket := srtgo.NewSrtSocket("", 0, srtgo.DefaultOptions())
	if socket == nil {
		return fmt.Errorf("failed to create SRT socket")
	}
	defer socket.Close()

	ss.socket = socket

	// Configure socket options
	socket.SetSockOptInt(srtgo.SRTO_RCVBUF, 1024*1024*10)     // 10MB receive buffer
	socket.SetSockOptInt(srtgo.SRTO_SNDBUF, 1024*1024*10)     // 10MB send buffer
	socket.SetSockOptInt(srtgo.SRTO_LATENCY, 120)            // 120ms latency
	socket.SetSockOptInt(srtgo.SRTO_RCVLATENCY, 120)         // 120ms receive latency
	socket.SetSockOptInt(srtgo.SRTO_PEERLATENCY, 120)        // 120ms peer latency
	socket.SetSockOptBool(srtgo.SRTO_TLPKTDROP, true)        // Enable too-late packet drop
	socket.SetSockOptBool(srtgo.SRTO_NAKREPORT, true)        // Enable NAK reports
	socket.SetSockOptInt(srtgo.SRTO_CONNTIMEO, 3000)         // 3 second connection timeout
	socket.SetSockOptString(srtgo.SRTO_PASSPHRASE, ss.authSecret) // Set encryption passphrase

	// Bind to port
	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", ss.port))
	if err != nil {
		return fmt.Errorf("failed to resolve UDP address: %w", err)
	}

	if err := socket.Bind(addr.IP.String(), uint16(ss.port)); err != nil {
		return fmt.Errorf("failed to bind to port %d: %w", ss.port, err)
	}

	// Listen for connections
	if err := socket.Listen(10); err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	// Accept connections in a goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				ss.logger.Info().Msg("SRT server context cancelled, stopping")
				return
			default:
				// Accept with timeout
				socket.SetSockOptInt(srtgo.SRTO_RCVTIMEO, 1000) // 1 second timeout
				
				clientSocket, clientAddr, err := socket.Accept()
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					// Timeout is expected, continue
					if err.Error() != "Connection setup failure: connection timed out" {
						ss.logger.Error().Err(err).Msg("Failed to accept SRT connection")
					}
					continue
				}

				go ss.handleConnection(ctx, clientSocket, clientAddr)
			}
		}
	}()

	// Monitor active streams
	go ss.monitorStreams(ctx)

	<-ctx.Done()
	ss.logger.Info().Msg("SRT server stopped")
	return nil
}

// handleConnection handles a new SRT connection
func (ss *SRTServer) handleConnection(ctx context.Context, socket *srtgo.SrtSocket, addr *net.UDPAddr) {
	defer socket.Close()

	ss.logger.Info().Str("client_addr", addr.String()).Msg("New SRT connection")

	// Get stream ID from socket
	streamID, err := socket.GetSockOptString(srtgo.SRTO_STREAMID)
	if err != nil || streamID == "" {
		ss.logger.Error().Err(err).Msg("Failed to get stream ID")
		return
	}

	// Validate stream key (stream ID contains the key)
	streamKey := streamID
	validStreamID, userID, err := ss.streamManager.ValidateStreamKey(ctx, streamKey)
	if err != nil {
		ss.logger.Error().Err(err).Str("stream_key", streamKey).Msg("Invalid stream key")
		return
	}

	// Start the stream
	if err := ss.streamManager.StartStream(ctx, validStreamID, streamKey, userID, "srt"); err != nil {
		ss.logger.Error().Err(err).Str("stream_id", validStreamID).Msg("Failed to start stream")
		return
	}

	// Create SRT stream object
	srtStream := &SRTStream{
		StreamID:     validStreamID,
		StreamKey:    streamKey,
		UserID:       userID,
		Socket:       socket,
		StartTime:    time.Now(),
		LastActivity: time.Now(),
	}

	// Store active stream
	ss.activeStreams.Store(validStreamID, srtStream)
	defer func() {
		ss.activeStreams.Delete(validStreamID)
		ss.streamManager.StopStream(ctx, validStreamID)
		ss.logger.Info().Str("stream_id", validStreamID).Msg("SRT stream ended")
	}()

	// Handle stream data
	ss.handleStreamData(ctx, srtStream)
}

// handleStreamData processes incoming SRT stream data
func (ss *SRTServer) handleStreamData(ctx context.Context, stream *SRTStream) {
	buffer := make([]byte, 1316) // SRT packet size (1316 bytes for MPEG-TS)
	
	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Set read timeout
			stream.Socket.SetSockOptInt(srtgo.SRTO_RCVTIMEO, 1000) // 1 second timeout
			
			// Read data from socket
			n, err := stream.Socket.Read(buffer)
			if err != nil {
				if err.Error() == "Connection setup failure: connection timed out" {
					continue // Timeout is expected
				}
				ss.logger.Error().Err(err).Msg("Failed to read from SRT socket")
				return
			}

			if n > 0 {
				// Update stream statistics
				stream.mu.Lock()
				stream.BytesReceived += int64(n)
				stream.PacketsReceived++
				stream.LastActivity = time.Now()
				
				// Get SRT statistics
				stats := stream.Socket.Stats()
				if stats != nil {
					stream.Bandwidth = stats.Bandwidth
					stream.PacketLoss = stats.PacketLossRate
					stream.RTT = stats.RTT
				}
				stream.mu.Unlock()

				// Forward data to stream manager
				timestamp := time.Since(stream.StartTime)
				if err := ss.streamManager.WriteSegment(ctx, stream.StreamID, buffer[:n], timestamp); err != nil {
					ss.logger.Error().Err(err).Msg("Failed to write segment")
				}
			}
		}
	}
}

// monitorStreams monitors active streams for timeouts and statistics
func (ss *SRTServer) monitorStreams(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			ss.activeStreams.Range(func(key, value interface{}) bool {
				stream := value.(*SRTStream)
				stream.mu.RLock()
				lastActivity := stream.LastActivity
				streamID := stream.StreamID
				bandwidth := stream.Bandwidth
				packetLoss := stream.PacketLoss
				rtt := stream.RTT
				stream.mu.RUnlock()

				// Log stream statistics
				ss.logger.Debug().
					Str("stream_id", streamID).
					Int64("bandwidth", bandwidth).
					Float64("packet_loss", packetLoss).
					Int("rtt", rtt).
					Msg("SRT stream statistics")

				// Check for inactive streams (no data for 30 seconds)
				if now.Sub(lastActivity) > 30*time.Second {
					ss.logger.Warn().
						Str("stream_id", streamID).
						Dur("inactive_for", now.Sub(lastActivity)).
						Msg("SRT stream inactive, closing")
					
					// Close the stream
					ss.activeStreams.Delete(key)
					ss.streamManager.StopStream(ctx, streamID)
					if stream.Socket != nil {
						stream.Socket.Close()
					}
				}
				return true
			})
		}
	}
}

// GetActiveStreams returns information about active SRT streams
func (ss *SRTServer) GetActiveStreams() []SRTStreamInfo {
	var streams []SRTStreamInfo
	
	ss.activeStreams.Range(func(key, value interface{}) bool {
		stream := value.(*SRTStream)
		stream.mu.RLock()
		info := SRTStreamInfo{
			StreamID:        stream.StreamID,
			UserID:          stream.UserID,
			Protocol:        "SRT",
			StartTime:       stream.StartTime,
			Duration:        time.Since(stream.StartTime),
			BytesReceived:   stream.BytesReceived,
			PacketsReceived: stream.PacketsReceived,
			Latency:         stream.Latency,
			Bandwidth:       stream.Bandwidth,
			PacketLoss:      stream.PacketLoss,
			RTT:             stream.RTT,
		}
		stream.mu.RUnlock()
		
		streams = append(streams, info)
		return true
	})
	
	return streams
}

// SRTStreamInfo contains information about an active SRT stream
type SRTStreamInfo struct {
	StreamID        string
	UserID          string
	Protocol        string
	StartTime       time.Time
	Duration        time.Duration
	BytesReceived   int64
	PacketsReceived int64
	Latency         int     // milliseconds
	Bandwidth       int64   // bytes per second
	PacketLoss      float64 // percentage
	RTT             int     // round trip time in milliseconds
}

// Stop stops the SRT server
func (ss *SRTServer) Stop() error {
	fmt.Println("[STREAMS-INGEST-SRT] Stopping SRT server")
	ss.logger.Info().Msg("Stopping SRT server")
	
	// Close all active streams
	ss.activeStreams.Range(func(key, value interface{}) bool {
		stream := value.(*SRTStream)
		if stream.Socket != nil {
			stream.Socket.Close()
		}
		ss.streamManager.StopStream(context.Background(), stream.StreamID)
		return true
	})
	
	// Clear active streams
	ss.activeStreams = sync.Map{}
	
	// Close server socket
	if ss.socket != nil {
		ss.socket.Close()
	}
	
	return nil
}

// SetLatency configures the SRT latency for all new connections
func (ss *SRTServer) SetLatency(latencyMs int) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	
	if ss.socket != nil {
		ss.socket.SetSockOptInt(srtgo.SRTO_LATENCY, latencyMs)
		ss.socket.SetSockOptInt(srtgo.SRTO_RCVLATENCY, latencyMs)
		ss.socket.SetSockOptInt(srtgo.SRTO_PEERLATENCY, latencyMs)
	}
	
	ss.logger.Info().Int("latency_ms", latencyMs).Msg("SRT latency updated")
}

// EnableEncryption enables or disables SRT encryption
func (ss *SRTServer) EnableEncryption(enable bool, passphrase string) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	
	if ss.socket != nil {
		if enable {
			ss.socket.SetSockOptString(srtgo.SRTO_PASSPHRASE, passphrase)
			ss.socket.SetSockOptInt(srtgo.SRTO_PBKEYLEN, 32) // AES-256
		} else {
			ss.socket.SetSockOptString(srtgo.SRTO_PASSPHRASE, "")
			ss.socket.SetSockOptInt(srtgo.SRTO_PBKEYLEN, 0)
		}
	}
	
	ss.logger.Info().Bool("encrypted", enable).Msg("SRT encryption updated")
}