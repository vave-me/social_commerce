package webhooks

import (
	"context"
	"fmt"
	"middleman/streams/internal/domain"
	"time"

	"github.com/rs/zerolog"
)

// StreamingWebhookIntegration integrates webhook notifications with streaming events
type StreamingWebhookIntegration struct {
	manager *WebhookManager
	logger  zerolog.Logger
}

// NewStreamingWebhookIntegration creates a new streaming webhook integration
func NewStreamingWebhookIntegration(logger zerolog.Logger) *StreamingWebhookIntegration {
	fmt.Println("[STREAMS-WEBHOOK-INT] Initializing webhook integration")
	return &StreamingWebhookIntegration{
		manager: NewWebhookManager(logger),
		logger:  logger,
	}
}

// Start starts the webhook integration
func (swi *StreamingWebhookIntegration) Start(ctx context.Context) {
	fmt.Println("[STREAMS-WEBHOOK-INT] Starting webhook integration")
	swi.manager.Start(ctx)
}

// OnStreamCreated handles stream created events
func (swi *StreamingWebhookIntegration) OnStreamCreated(stream *domain.Stream) {
	fmt.Printf("[STREAMS-WEBHOOK-INT] OnStreamCreated event for stream %s\n", stream.ID())
	event := WebhookEvent{
		Type:      EventStreamCreated,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id":    stream.ID(),
			"title":        stream.Name,        // Stream uses Name not Title
			"description":  stream.Description,
			"stream_type":  stream.StreamType,
			"access_type":  stream.AccessType,
			"created_at":   stream.CreatedAt,
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnStreamStarted handles stream started events (for live streams)
func (swi *StreamingWebhookIntegration) OnStreamStarted(streamID string, sessionID string) {
	fmt.Printf("[STREAMS-WEBHOOK-INT] OnStreamStarted event for stream %s, session %s\n", streamID, sessionID)
	event := WebhookEvent{
		Type:      EventStreamStarted,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id":  streamID,
			"session_id": sessionID,
			"started_at": time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnStreamStopped handles stream stopped events
func (swi *StreamingWebhookIntegration) OnStreamStopped(streamID string, sessionID string, duration int64) {
	event := WebhookEvent{
		Type:      EventStreamStopped,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id":  streamID,
			"session_id": sessionID,
			"duration":   duration,
			"stopped_at": time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnLiveStreamStarted handles live stream started events
func (swi *StreamingWebhookIntegration) OnLiveStreamStarted(liveStream *domain.LiveStream) {
	event := WebhookEvent{
		Type:      EventLiveStreamStarted,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"live_stream_id": liveStream.ID(),
			"title":          liveStream.Title,
			"category_id":    liveStream.CategoryID,     // Use CategoryID not ChannelID
			"user_id":        liveStream.UserSellerID,   // Use UserSellerID
			"stream_key":     liveStream.StreamKey,
			"started_at":     liveStream.ActualStartTime,
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnLiveStreamStopped handles live stream stopped events
func (swi *StreamingWebhookIntegration) OnLiveStreamStopped(liveStreamID string, peakViewers int32, duration int64) {
	event := WebhookEvent{
		Type:      EventLiveStreamStopped,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"live_stream_id": liveStreamID,
			"peak_viewers":   peakViewers,
			"duration":       duration,
			"stopped_at":     time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnRecordingReady handles recording ready events
func (swi *StreamingWebhookIntegration) OnRecordingReady(recording *domain.Recording) {
	event := WebhookEvent{
		Type:      EventRecordingReady,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"recording_id":    recording.ID(),
			"stream_id":       recording.StreamID,     // Use StreamID
			"title":           recording.Title,
			"duration":        recording.Duration,
			"file_size":       recording.FileSize,
			"file_path":       recording.FilePath,     // Use FilePath
			"published_at":    recording.PublishedAt,  // Use PublishedAt
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnRecordingFailed handles recording failed events
func (swi *StreamingWebhookIntegration) OnRecordingFailed(recordingID string, error string) {
	event := WebhookEvent{
		Type:      EventRecordingFailed,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"recording_id": recordingID,
			"error":        error,
			"failed_at":    time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnViewerJoined handles viewer joined events
func (swi *StreamingWebhookIntegration) OnViewerJoined(streamID string, userID string, sessionID string) {
	event := WebhookEvent{
		Type:      EventViewerJoined,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id":  streamID,
			"user_id":    userID,
			"session_id": sessionID,
			"joined_at":  time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnViewerLeft handles viewer left events
func (swi *StreamingWebhookIntegration) OnViewerLeft(streamID string, userID string, sessionID string, watchTime int64) {
	event := WebhookEvent{
		Type:      EventViewerLeft,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id":   streamID,
			"user_id":     userID,
			"session_id":  sessionID,
			"watch_time":  watchTime,
			"left_at":     time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnIngestStarted handles ingest started events
func (swi *StreamingWebhookIntegration) OnIngestStarted(streamID string, streamKey string, protocol string) {
	event := WebhookEvent{
		Type:      EventIngestStarted,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id":  streamID,
			"stream_key": streamKey,
			"protocol":   protocol, // RTMP, SRT, WebRTC
			"started_at": time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnIngestStopped handles ingest stopped events
func (swi *StreamingWebhookIntegration) OnIngestStopped(streamID string, streamKey string, bytesReceived int64) {
	event := WebhookEvent{
		Type:      EventIngestStopped,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id":       streamID,
			"stream_key":      streamKey,
			"bytes_received":  bytesReceived,
			"stopped_at":      time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnTranscodingComplete handles transcoding complete events
func (swi *StreamingWebhookIntegration) OnTranscodingComplete(streamID string, qualities []string, duration int64) {
	event := WebhookEvent{
		Type:      EventTranscodingComplete,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id":    streamID,
			"qualities":    qualities,
			"duration":     duration,
			"completed_at": time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// OnTranscodingFailed handles transcoding failed events
func (swi *StreamingWebhookIntegration) OnTranscodingFailed(streamID string, error string) {
	event := WebhookEvent{
		Type:      EventTranscodingFailed,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"stream_id": streamID,
			"error":     error,
			"failed_at": time.Now(),
		},
	}
	
	swi.manager.SendEvent(event)
}

// RegisterEndpoint registers a webhook endpoint
func (swi *StreamingWebhookIntegration) RegisterEndpoint(endpoint WebhookEndpoint) error {
	return swi.manager.RegisterEndpoint(endpoint)
}

// UnregisterEndpoint unregisters a webhook endpoint
func (swi *StreamingWebhookIntegration) UnregisterEndpoint(endpointID string) error {
	return swi.manager.UnregisterEndpoint(endpointID)
}