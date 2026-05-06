package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v3"
	_ "github.com/pion/webrtc/v3/pkg/media"
	"github.com/rs/zerolog"
)

// WebRTCServer handles WebRTC stream ingestion and playback
type WebRTCServer struct {
	port          int
	authSecret    string
	streamManager StreamManager
	logger        zerolog.Logger
	config        webrtc.Configuration
	upgrader      websocket.Upgrader
	activeStreams sync.Map // map[string]*WebRTCStream
	mu            sync.RWMutex
}

// WebRTCStream represents an active WebRTC stream
type WebRTCStream struct {
	StreamID        string
	StreamKey       string
	UserID          string
	PeerConnection  *webrtc.PeerConnection
	VideoTrack      *webrtc.TrackLocalStaticRTP
	AudioTrack      *webrtc.TrackLocalStaticRTP
	StartTime       time.Time
	BytesReceived   int64
	PacketsReceived int64
	LastActivity    time.Time
	IsPublisher     bool
	Viewers         sync.Map // map[string]*WebRTCViewer
	mu              sync.RWMutex
}

// WebRTCViewer represents a viewer connection
type WebRTCViewer struct {
	ViewerID       string
	PeerConnection *webrtc.PeerConnection
	ConnectedAt    time.Time
}

// SignalMessage represents WebRTC signaling messages
type SignalMessage struct {
	Type      string                     `json:"type"`
	StreamKey string                     `json:"streamKey,omitempty"`
	StreamID  string                     `json:"streamId,omitempty"`
	SDP       *webrtc.SessionDescription `json:"sdp,omitempty"`
	Candidate *webrtc.ICECandidate       `json:"candidate,omitempty"`
}

// NewWebRTCServer creates a new WebRTC server
func NewWebRTCServer(port int, authSecret string, streamManager StreamManager, logger zerolog.Logger) *WebRTCServer {
	// Configure STUN/TURN servers
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
			// Add TURN server if available
			// {
			//     URLs:       []string{"turn:turn.example.com:3478"},
			//     Username:   "username",
			//     Credential: "password",
			// },
		},
		SDPSemantics: webrtc.SDPSemanticsUnifiedPlanWithFallback,
	}

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			// In production, validate origin
			return true
		},
	}

	return &WebRTCServer{
		port:          port,
		authSecret:    authSecret,
		streamManager: streamManager,
		logger:        logger,
		config:        config,
		upgrader:      upgrader,
	}
}

// Start starts the WebRTC signaling server
func (ws *WebRTCServer) Start(ctx context.Context) error {
	ws.logger.Info().Int("port", ws.port).Msg("Starting WebRTC signaling server")

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", ws.handleWebSocket)
	mux.HandleFunc("/health", ws.handleHealth)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", ws.port),
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			ws.logger.Error().Err(err).Msg("WebRTC server error")
		}
	}()

	// Monitor active streams
	go ws.monitorStreams(ctx)

	<-ctx.Done()
	ws.logger.Info().Msg("WebRTC server stopping")

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		ws.logger.Error().Err(err).Msg("WebRTC server shutdown error")
	}

	return nil
}

// handleWebSocket handles WebSocket connections for signaling
func (ws *WebRTCServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		ws.logger.Error().Err(err).Msg("Failed to upgrade WebSocket")
		return
	}
	defer conn.Close()

	ws.logger.Debug().Str("remote_addr", r.RemoteAddr).Msg("New WebSocket connection")

	for {
		var msg SignalMessage
		if err := conn.ReadJSON(&msg); err != nil {
			if err != io.EOF {
				ws.logger.Error().Err(err).Msg("Failed to read WebSocket message")
			}
			break
		}

		switch msg.Type {
		case "publish":
			ws.handlePublish(conn, &msg)
		case "subscribe":
			ws.handleSubscribe(conn, &msg)
		case "offer":
			ws.handleOffer(conn, &msg)
		case "answer":
			ws.handleAnswer(conn, &msg)
		case "candidate":
			ws.handleCandidate(conn, &msg)
		default:
			ws.logger.Warn().Str("type", msg.Type).Msg("Unknown message type")
		}
	}
}

// handlePublish handles a publisher connection
func (ws *WebRTCServer) handlePublish(conn *websocket.Conn, msg *SignalMessage) {
	ws.logger.Info().Str("stream_key", msg.StreamKey).Msg("WebRTC publish request")

	// Validate stream key
	streamID, userID, err := ws.streamManager.ValidateStreamKey(context.Background(), msg.StreamKey)
	if err != nil {
		ws.logger.Error().Err(err).Str("stream_key", msg.StreamKey).Msg("Invalid stream key")
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Invalid stream key"})
		return
	}

	// Create peer connection
	peerConnection, err := webrtc.NewPeerConnection(ws.config)
	if err != nil {
		ws.logger.Error().Err(err).Msg("Failed to create peer connection")
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Failed to create connection"})
		return
	}

	// Create video track
	videoTrack, err := webrtc.NewTrackLocalStaticRTP(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
		"video",
		"webrtc-video",
	)
	if err != nil {
		ws.logger.Error().Err(err).Msg("Failed to create video track")
		peerConnection.Close()
		return
	}

	// Create audio track
	audioTrack, err := webrtc.NewTrackLocalStaticRTP(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus},
		"audio",
		"webrtc-audio",
	)
	if err != nil {
		ws.logger.Error().Err(err).Msg("Failed to create audio track")
		peerConnection.Close()
		return
	}

	// Add tracks to peer connection
	if _, err := peerConnection.AddTrack(videoTrack); err != nil {
		ws.logger.Error().Err(err).Msg("Failed to add video track")
		peerConnection.Close()
		return
	}

	if _, err := peerConnection.AddTrack(audioTrack); err != nil {
		ws.logger.Error().Err(err).Msg("Failed to add audio track")
		peerConnection.Close()
		return
	}

	// Create and store stream
	stream := &WebRTCStream{
		StreamID:       streamID,
		StreamKey:      msg.StreamKey,
		UserID:         userID,
		PeerConnection: peerConnection,
		VideoTrack:     videoTrack,
		AudioTrack:     audioTrack,
		StartTime:      time.Now(),
		LastActivity:   time.Now(),
		IsPublisher:    true,
	}

	ws.activeStreams.Store(streamID, stream)

	// Start the stream
	if err := ws.streamManager.StartStream(context.Background(), streamID, msg.StreamKey, userID, "webrtc"); err != nil {
		ws.logger.Error().Err(err).Str("stream_id", streamID).Msg("Failed to start stream")
		ws.activeStreams.Delete(streamID)
		peerConnection.Close()
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Failed to start stream"})
		return
	}

	// Handle incoming tracks
	peerConnection.OnTrack(func(track *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		ws.handleIncomingTrack(stream, track, receiver)
	})

	// Handle ICE connection state changes
	peerConnection.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		ws.logger.Debug().
			Str("stream_id", streamID).
			Str("state", state.String()).
			Msg("ICE connection state changed")

		if state == webrtc.ICEConnectionStateFailed || state == webrtc.ICEConnectionStateClosed {
			ws.closeStream(streamID)
		}
	})

	// Send success response
	conn.WriteJSON(SignalMessage{
		Type:     "publish-ready",
		StreamID: streamID,
	})
}

// handleSubscribe handles a viewer subscription
func (ws *WebRTCServer) handleSubscribe(conn *websocket.Conn, msg *SignalMessage) {
	ws.logger.Info().Str("stream_id", msg.StreamID).Msg("WebRTC subscribe request")

	// Find active stream
	streamInterface, ok := ws.activeStreams.Load(msg.StreamID)
	if !ok {
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Stream not found"})
		return
	}

	stream := streamInterface.(*WebRTCStream)

	// Create peer connection for viewer
	peerConnection, err := webrtc.NewPeerConnection(ws.config)
	if err != nil {
		ws.logger.Error().Err(err).Msg("Failed to create peer connection")
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Failed to create connection"})
		return
	}

	// Add video track from publisher
	if stream.VideoTrack != nil {
		if _, err := peerConnection.AddTrack(stream.VideoTrack); err != nil {
			ws.logger.Error().Err(err).Msg("Failed to add video track to viewer")
			peerConnection.Close()
			return
		}
	}

	// Add audio track from publisher
	if stream.AudioTrack != nil {
		if _, err := peerConnection.AddTrack(stream.AudioTrack); err != nil {
			ws.logger.Error().Err(err).Msg("Failed to add audio track to viewer")
			peerConnection.Close()
			return
		}
	}

	// Create viewer object
	viewerID := fmt.Sprintf("viewer-%d", time.Now().UnixNano())
	viewer := &WebRTCViewer{
		ViewerID:       viewerID,
		PeerConnection: peerConnection,
		ConnectedAt:    time.Now(),
	}

	// Store viewer
	stream.Viewers.Store(viewerID, viewer)

	// Handle ICE connection state changes
	peerConnection.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		ws.logger.Debug().
			Str("viewer_id", viewerID).
			Str("state", state.String()).
			Msg("Viewer ICE connection state changed")

		if state == webrtc.ICEConnectionStateFailed || state == webrtc.ICEConnectionStateClosed {
			stream.Viewers.Delete(viewerID)
			peerConnection.Close()
		}
	})

	// Send success response
	conn.WriteJSON(SignalMessage{
		Type:     "subscribe-ready",
		StreamID: msg.StreamID,
	})
}

// handleOffer handles SDP offer
func (ws *WebRTCServer) handleOffer(conn *websocket.Conn, msg *SignalMessage) {
	if msg.SDP == nil {
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Invalid SDP"})
		return
	}

	// Find stream
	streamInterface, ok := ws.activeStreams.Load(msg.StreamID)
	if !ok {
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Stream not found"})
		return
	}

	stream := streamInterface.(*WebRTCStream)

	// Set remote description
	if err := stream.PeerConnection.SetRemoteDescription(*msg.SDP); err != nil {
		ws.logger.Error().Err(err).Msg("Failed to set remote description")
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Failed to set SDP"})
		return
	}

	// Create answer
	answer, err := stream.PeerConnection.CreateAnswer(nil)
	if err != nil {
		ws.logger.Error().Err(err).Msg("Failed to create answer")
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Failed to create answer"})
		return
	}

	// Set local description
	if err := stream.PeerConnection.SetLocalDescription(answer); err != nil {
		ws.logger.Error().Err(err).Msg("Failed to set local description")
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Failed to set SDP"})
		return
	}

	// Send answer
	conn.WriteJSON(SignalMessage{
		Type:     "answer",
		StreamID: msg.StreamID,
		SDP:      &answer,
	})
}

// handleAnswer handles SDP answer
func (ws *WebRTCServer) handleAnswer(conn *websocket.Conn, msg *SignalMessage) {
	if msg.SDP == nil {
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Invalid SDP"})
		return
	}

	// Find stream
	streamInterface, ok := ws.activeStreams.Load(msg.StreamID)
	if !ok {
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Stream not found"})
		return
	}

	stream := streamInterface.(*WebRTCStream)

	// Set remote description
	if err := stream.PeerConnection.SetRemoteDescription(*msg.SDP); err != nil {
		ws.logger.Error().Err(err).Msg("Failed to set remote description")
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Failed to set SDP"})
		return
	}
}

// handleCandidate handles ICE candidate
func (ws *WebRTCServer) handleCandidate(conn *websocket.Conn, msg *SignalMessage) {
	if msg.Candidate == nil {
		return
	}

	// Find stream
	streamInterface, ok := ws.activeStreams.Load(msg.StreamID)
	if !ok {
		conn.WriteJSON(SignalMessage{Type: "error", StreamID: "Stream not found"})
		return
	}

	stream := streamInterface.(*WebRTCStream)

	// Add ICE candidate
	if err := stream.PeerConnection.AddICECandidate(*msg.Candidate); err != nil {
		ws.logger.Error().Err(err).Msg("Failed to add ICE candidate")
	}
}

// handleIncomingTrack handles incoming media track from publisher
func (ws *WebRTCServer) handleIncomingTrack(stream *WebRTCStream, track *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
	ws.logger.Info().
		Str("stream_id", stream.StreamID).
		Str("kind", track.Kind().String()).
		Str("codec", track.Codec().MimeType).
		Msg("Received track")

	// Update activity
	stream.mu.Lock()
	stream.LastActivity = time.Now()
	stream.mu.Unlock()

	// Read RTP packets
	go func() {
		// Send RTCP packets
		go func() {
			ticker := time.NewTicker(3 * time.Second)
			defer ticker.Stop()

			for range ticker.C {
				if err := stream.PeerConnection.WriteRTCP([]rtcp.Packet{
					&rtcp.PictureLossIndication{
						MediaSSRC: uint32(track.SSRC()),
					},
				}); err != nil {
					return
				}
			}
		}()

		// Process incoming packets
		buf := make([]byte, 1500)
		for {
			n, _, err := track.Read(buf)
			if err != nil {
				if err != io.EOF {
					ws.logger.Error().Err(err).Msg("Failed to read track")
				}
				return
			}

			// Update statistics
			stream.mu.Lock()
			stream.BytesReceived += int64(n)
			stream.PacketsReceived++
			stream.LastActivity = time.Now()
			stream.mu.Unlock()

			// Forward to all viewers
			stream.Viewers.Range(func(key, value interface{}) bool {
				viewer := value.(*WebRTCViewer)

				// Write to appropriate track based on kind
				if track.Kind() == webrtc.RTPCodecTypeVideo && stream.VideoTrack != nil {
					if _, err := stream.VideoTrack.Write(buf[:n]); err != nil {
						ws.logger.Error().Err(err).Msg("Failed to write video to viewer")
					}
				} else if track.Kind() == webrtc.RTPCodecTypeAudio && stream.AudioTrack != nil {
					if _, err := stream.AudioTrack.Write(buf[:n]); err != nil {
						ws.logger.Error().Err(err).Msg("Failed to write audio to viewer")
					}
				}

				return true
			})

			// Forward to stream manager for recording/transcoding
			timestamp := time.Since(stream.StartTime)
			if err := ws.streamManager.WriteSegment(context.Background(), stream.StreamID, buf[:n], timestamp); err != nil {
				ws.logger.Error().Err(err).Msg("Failed to write segment")
			}
		}
	}()
}

// handleHealth handles health check endpoint
func (ws *WebRTCServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	stats := ws.GetStats()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// monitorStreams monitors active streams
func (ws *WebRTCServer) monitorStreams(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			ws.activeStreams.Range(func(key, value interface{}) bool {
				stream := value.(*WebRTCStream)
				stream.mu.RLock()
				lastActivity := stream.LastActivity
				streamID := stream.StreamID
				stream.mu.RUnlock()

				// Check for inactive streams
				if now.Sub(lastActivity) > 30*time.Second {
					ws.logger.Warn().
						Str("stream_id", streamID).
						Dur("inactive_for", now.Sub(lastActivity)).
						Msg("WebRTC stream inactive, closing")

					ws.closeStream(streamID)
				}
				return true
			})
		}
	}
}

// closeStream closes a stream and cleans up resources
func (ws *WebRTCServer) closeStream(streamID string) {
	streamInterface, ok := ws.activeStreams.Load(streamID)
	if !ok {
		return
	}

	stream := streamInterface.(*WebRTCStream)

	// Close all viewer connections
	stream.Viewers.Range(func(key, value interface{}) bool {
		viewer := value.(*WebRTCViewer)
		viewer.PeerConnection.Close()
		return true
	})

	// Close publisher connection
	if stream.PeerConnection != nil {
		stream.PeerConnection.Close()
	}

	// Remove from active streams
	ws.activeStreams.Delete(streamID)

	// Stop stream in manager
	ws.streamManager.StopStream(context.Background(), streamID)

	ws.logger.Info().Str("stream_id", streamID).Msg("WebRTC stream closed")
}

// GetStats returns WebRTC server statistics
func (ws *WebRTCServer) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})

	var activeStreams []map[string]interface{}
	var totalViewers int

	ws.activeStreams.Range(func(key, value interface{}) bool {
		stream := value.(*WebRTCStream)
		stream.mu.RLock()

		viewerCount := 0
		stream.Viewers.Range(func(k, v interface{}) bool {
			viewerCount++
			return true
		})

		streamStats := map[string]interface{}{
			"stream_id":        stream.StreamID,
			"user_id":          stream.UserID,
			"is_publisher":     stream.IsPublisher,
			"start_time":       stream.StartTime,
			"duration":         time.Since(stream.StartTime).Seconds(),
			"bytes_received":   stream.BytesReceived,
			"packets_received": stream.PacketsReceived,
			"viewer_count":     viewerCount,
		}
		stream.mu.RUnlock()

		activeStreams = append(activeStreams, streamStats)
		totalViewers += viewerCount
		return true
	})

	stats["active_streams"] = activeStreams
	stats["total_streams"] = len(activeStreams)
	stats["total_viewers"] = totalViewers
	stats["server_time"] = time.Now()

	return stats
}

// Stop stops the WebRTC server
func (ws *WebRTCServer) Stop() error {
	ws.logger.Info().Msg("Stopping WebRTC server")

	// Close all active streams
	ws.activeStreams.Range(func(key, value interface{}) bool {
		ws.closeStream(key.(string))
		return true
	})

	return nil
}
