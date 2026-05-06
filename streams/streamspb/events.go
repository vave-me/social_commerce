package streamspb

import (
	"middleman/internal/registry"
	"middleman/internal/registry/serdes"
)

// Channels
const (
	StreamAggregateChannel     = "middleman.streams.events.Stream"
	LiveStreamAggregateChannel = "middleman.streams.events.LiveStream"
)

// Stream Event Names
const (
	StreamCreatedEvent            = "streamsapi.StreamCreated"
	StreamUpdatedEvent            = "streamsapi.StreamUpdated"
	StreamPublishedEvent          = "streamsapi.StreamPublished"
	StreamArchivedEvent           = "streamsapi.StreamArchived"
	StreamDeletedEvent            = "streamsapi.StreamDeleted"
	StreamPriceSetEvent           = "streamsapi.StreamPriceSet"
	StreamViewedEvent             = "streamsapi.StreamViewed"
	StreamRatedEvent              = "streamsapi.StreamRated"
	UserAccessGrantedEvent        = "streamsapi.UserAccessGranted"
	UserAccessRevokedEvent        = "streamsapi.UserAccessRevoked"
	WatchProgressUpdatedEvent     = "streamsapi.WatchProgressUpdated"
	
	// Live stream events
	LiveStreamCreatedEvent        = "streamsapi.LiveStreamCreated"
	LiveStreamStartedEvent        = "streamsapi.LiveStreamStarted"
	LiveStreamStoppedEvent        = "streamsapi.LiveStreamStopped"
	LiveStreamConfiguredEvent     = "streamsapi.LiveStreamConfigured"
	ViewerJoinedEvent             = "streamsapi.ViewerJoined"
	ViewerLeftEvent               = "streamsapi.ViewerLeft"
)

// Registrations and Serde
func Registrations(reg registry.Registry) error {
	return RegistrationsWithSerde(serdes.NewProtoSerde(reg))
}

func RegistrationsWithSerde(serde registry.Serde) error {
	// Stream events
	if err := serde.Register(&StreamCreated{}); err != nil {
		return err
	}
	if err := serde.Register(&StreamPublished{}); err != nil {
		return err
	}
	if err := serde.Register(&StreamArchived{}); err != nil {
		return err
	}
	if err := serde.Register(&StreamViewed{}); err != nil {
		return err
	}
	if err := serde.Register(&StreamRated{}); err != nil {
		return err
	}
	
	return nil
}

func (*StreamCreated) Key() string   { return StreamCreatedEvent }
func (*StreamPublished) Key() string { return StreamPublishedEvent }
func (*StreamArchived) Key() string  { return StreamArchivedEvent }
func (*StreamViewed) Key() string    { return StreamViewedEvent }
func (*StreamRated) Key() string     { return StreamRatedEvent }