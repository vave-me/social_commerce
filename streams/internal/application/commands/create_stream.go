package commands

import (
	"context"
	"fmt"
	
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type CreateStream struct {
	StreamID      string
	Title         string
	Description   string
	Synopsis      string
	StreamType    domain.StreamType
	StreamURL     string
	ThumbnailURL  string
	TrailerURL    string
	Duration      int64
	ContentRating domain.ContentRating
	AccessType    domain.AccessType
	Genre         []string
	Language      string
	Country       string
	Studio        string
}

type CreateStreamHandler struct {
	streams   domain.StreamRepository
	catalog   domain.StreamCatalogRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewCreateStreamHandler(
	streams domain.StreamRepository,
	catalog domain.StreamCatalogRepository,
	publisher ddd.EventPublisher[ddd.Event],
) CreateStreamHandler {
	return CreateStreamHandler{
		streams:   streams,
		catalog:   catalog,
		publisher: publisher,
	}
}

func (h CreateStreamHandler) CreateStream(ctx context.Context, cmd CreateStream) error {
	fmt.Printf("[STREAMS-APP] CreateStream command - ID: %s, Title: %s, Type: %s\n", cmd.StreamID, cmd.Title, cmd.StreamType)
	
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		fmt.Printf("[STREAMS-APP] CreateStream ERROR loading stream %s: %v\n", cmd.StreamID, err)
		return err
	}

	// Create a simplified user ID from the context or a default
	userID := "system" // This should come from context in production
	categoryID := "default" // This should be determined from stream type or config
	
	event, err := stream.InitStream(
		cmd.StreamID,
		cmd.Title,
		cmd.Description,
		userID,
		categoryID,
		cmd.StreamType,
		cmd.Genre,
	)
	if err != nil {
		fmt.Printf("[STREAMS-APP] CreateStream ERROR initializing stream %s: %v\n", cmd.StreamID, err)
		return err
	}

	// Save the stream aggregate
	if err = h.streams.Save(ctx, stream); err != nil {
		fmt.Printf("[STREAMS-APP] CreateStream ERROR saving stream %s: %v\n", cmd.StreamID, err)
		return err
	}

	// Publish the domain event
	fmt.Printf("[STREAMS-APP] DEBUG - Event type: %T, Event name: %s\n", event, event.EventName())
	if err = h.publisher.Publish(ctx, event); err != nil {
		fmt.Printf("[STREAMS-APP] CreateStream ERROR publishing event for stream %s: %v\n", cmd.StreamID, err)
		return err
	}

	fmt.Printf("[STREAMS-APP] CreateStream SUCCESS - Stream %s created\n", cmd.StreamID)
	return nil
}