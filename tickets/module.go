package tickets

import (
	"context"
	"database/sql"
	"middleman/internal/am"
	"middleman/internal/amotel"
	"middleman/internal/amprom"
	"middleman/internal/ddd"
	"middleman/internal/di"
	"middleman/internal/es"
	"middleman/internal/jetstream"
	pg "middleman/internal/postgres"
	"middleman/internal/postgresotel"
	"middleman/internal/registry"
	"middleman/internal/registry/serdes"
	"middleman/internal/system"
	"middleman/internal/tm"
	"middleman/tickets/internal/application"
	"middleman/tickets/internal/constants"
	"middleman/tickets/internal/domain"
	"middleman/tickets/internal/grpc"
	"middleman/tickets/internal/handlers"
	"middleman/tickets/internal/postgres"
	"middleman/tickets/internal/rest"
	"middleman/tickets/ticketspb"

	"github.com/rs/zerolog"
)

type Module struct{}

func (m *Module) Startup(ctx context.Context, mono system.Service) (err error) {
	return Root(ctx, mono)
}

func Root(ctx context.Context, svc system.Service) (err error) {

	container := di.New()
	// setup Driven adapters
	container.AddSingleton(constants.RegistryKey, func(c di.Container) (any, error) {
		reg := registry.New()
		if err := registrations(reg); err != nil {
			return nil, err
		}
		if err := ticketspb.Registrations(reg); err != nil {
			return nil, err
		}
		return reg, nil
	})

	stream := jetstream.NewStream(svc.Config().Nats.Stream, svc.JS(), svc.Logger())
	container.AddSingleton(constants.DomainDispatcherKey, func(c di.Container) (any, error) {
		return ddd.NewEventDispatcher[ddd.Event](), nil
	})

	container.AddScoped(constants.DatabaseTransactionKey, func(c di.Container) (any, error) {
		return svc.DB().Begin()
	})

	sentCounter := amprom.SentMessagesCounter(constants.ServiceName)

	container.AddScoped(constants.MessagePublisherKey, func(c di.Container) (any, error) {
		tx := postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx))
		outboxStore := pg.NewOutboxStore(constants.OutboxTableName, tx)
		return am.NewMessagePublisher(
			stream,
			svc.Logger(),
			amotel.OtelMessageContextInjector(),
			sentCounter,
			tm.OutboxPublisher(outboxStore),
		), nil
	})
	container.AddSingleton(constants.MessageSubscriberKey, func(c di.Container) (any, error) {
		return am.NewMessageSubscriber(
			stream,
			svc.Logger(),
			amotel.OtelMessageContextExtractor(),
			amprom.ReceivedMessagesCounter(constants.ServiceName),
		), nil
	})
	container.AddScoped(constants.EventPublisherKey, func(c di.Container) (any, error) {
		return am.NewEventPublisher(
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.MessagePublisherKey).(am.MessagePublisher),
			svc.Logger(),
		), nil
	})
	container.AddScoped(constants.ReplyPublisherKey, func(c di.Container) (any, error) {
		return am.NewReplyPublisher(
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.MessagePublisherKey).(am.MessagePublisher),
			svc.Logger(),
		), nil
	})
	container.AddScoped(constants.InboxStoreKey, func(c di.Container) (any, error) {
		tx := postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx))
		return pg.NewInboxStore(constants.InboxTableName, tx), nil
	})
	container.AddScoped(constants.AggregateStoreKey, func(c di.Container) (any, error) {
		tx := postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx))
		reg := c.Get(constants.RegistryKey).(registry.Registry)
		return es.AggregateStoreWithMiddleware(
			pg.NewEventStore(constants.EventsTableName, tx, reg),
			pg.NewSnapshotStore(constants.SnapshotsTableName, tx, reg),
		), nil
	})

	// Match domain repository
	container.AddScoped(constants.MatchesRepoKey, func(c di.Container) (any, error) {
		return es.NewAggregateRepository[*domain.Match](
			domain.MatchAggregate,
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.AggregateStoreKey).(es.AggregateStore),
		), nil
	})

	// Ticket domain repository
	container.AddScoped(constants.TicketsRepoKey, func(c di.Container) (any, error) {
		return es.NewAggregateRepository[*domain.Ticket](
			domain.TicketAggregate,
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.AggregateStoreKey).(es.AggregateStore),
		), nil
	})

	// Stadium domain repository
	container.AddScoped(constants.StadiumsRepoKey, func(c di.Container) (any, error) {
		return es.NewAggregateRepository[*domain.Stadium](
			domain.StadiumAggregate,
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.AggregateStoreKey).(es.AggregateStore),
		), nil
	})

	// Season ticket domain repository
	container.AddScoped(constants.SeasonTicketsRepoKey, func(c di.Container) (any, error) {
		return es.NewAggregateRepository[*domain.SeasonTicket](
			domain.SeasonTicketAggregate,
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.AggregateStoreKey).(es.AggregateStore),
		), nil
	})

	// Match catalog repository (for read-side queries)
	container.AddScoped(constants.MatchCatalogRepoKey, func(c di.Container) (any, error) {
		return postgres.NewMatchCatalogRepository(
			constants.MatchesTableName,
			constants.SectorsTableName,
			constants.RowsTableName,
			constants.SeatsTableName,
			postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx)),
		), nil
	})

	// Match repository (for read-side queries)
	container.AddScoped("matchRepo", func(c di.Container) (any, error) {
		return postgres.NewMatchRepository(
			constants.MatchesTableName,
			postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx)),
		), nil
	})

	// Ticket repository (for read-side queries)
	container.AddScoped("ticketRepo", func(c di.Container) (any, error) {
		return postgres.NewTicketRepository(
			constants.TicketsTableName,
			postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx)),
		), nil
	})

	// setup application
	container.AddScoped(constants.ApplicationKey, func(c di.Container) (any, error) {
		return application.New(
			c.Get(constants.MatchesRepoKey).(domain.MatchDomainRepository),
			c.Get(constants.TicketsRepoKey).(domain.TicketDomainRepository),
			c.Get(constants.StadiumsRepoKey).(domain.StadiumDomainRepository),
			c.Get("matchRepo").(domain.MatchRepository),
			c.Get("ticketRepo").(domain.TicketRepository),
			c.Get(constants.MatchCatalogRepoKey).(domain.MatchCatalogRepository),
			c.Get(constants.DomainDispatcherKey).(ddd.EventPublisher[ddd.Event]),
		), nil
	})

	container.AddScoped(constants.MatchHandlersKey, func(c di.Container) (any, error) {
		return handlers.NewMatchHandlers(c.Get(constants.MatchCatalogRepoKey).(domain.MatchCatalogRepository)), nil
	})

	container.AddScoped(constants.TicketHandlersKey, func(c di.Container) (any, error) {
		return handlers.NewTicketHandlers(c.Get("ticketRepo").(domain.TicketRepository)), nil
	})

	container.AddScoped(constants.DomainEventHandlersKey, func(c di.Container) (any, error) {
		return handlers.NewDomainEventHandlers(c.Get(constants.EventPublisherKey).(am.EventPublisher)), nil
	})

	// Command handlers
	container.AddScoped(constants.CommandHandlersKey, func(c di.Container) (any, error) {
		return handlers.NewCommandHandlers(
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.ApplicationKey).(application.App),
			c.Get(constants.ReplyPublisherKey).(am.ReplyPublisher),
			tm.InboxHandler(c.Get(constants.InboxStoreKey).(tm.InboxStore)),
		), nil
	})

	outboxProcessor := tm.NewOutboxProcessor(
		stream,
		pg.NewOutboxStore(constants.OutboxTableName, svc.DB()),
	)

	// setup Driver adapters
	if err = grpc.RegisterServerTx(container, svc.RPC()); err != nil {
		return err
	}
	if err = rest.RegisterGateway(ctx, svc.Mux(), svc.Config().Rpc.Address()); err != nil {
		return err
	}
	if err = rest.RegisterSwagger(svc.Mux()); err != nil {
		return err
	}

	handlers.RegisterMatchHandlersTx(container)
	handlers.RegisterTicketHandlersTx(container)
	handlers.RegisterDomainEventHandlersTx(container)
	if err = handlers.RegisterCommandHandlersTx(container); err != nil {
		return err
	}

	startOutboxProcessor(ctx, outboxProcessor, svc.Logger())

	return nil
}

func registrations(reg registry.Registry) (err error) {
	serde := serdes.NewJsonSerde(reg)

	// Match aggregate
	if err = serde.Register(domain.Match{}, func(v any) error {
		match := v.(*domain.Match)
		match.Aggregate = es.NewAggregate("", domain.MatchAggregate)
		return nil
	}); err != nil {
		return
	}

	// Match events
	if err = serde.Register(domain.MatchCreated{}); err != nil {
		return
	}
	if err = serde.Register(domain.MatchUpdated{}); err != nil {
		return
	}
	if err = serde.Register(domain.MatchDateUpdated{}); err != nil {
		return
	}
	if err = serde.Register(domain.SeatPurchased{}); err != nil {
		return
	}
	if err = serde.Register(domain.SectorPricingUpdated{}); err != nil {
		return
	}
	if err = serde.Register(domain.SectorAdded{}); err != nil {
		return
	}
	if err = serde.Register(domain.RowAddedToSector{}); err != nil {
		return
	}
	if err = serde.Register(domain.SeatsInitialized{}); err != nil {
		return
	}
	if err = serde.Register(domain.DynamicPricingSet{}); err != nil {
		return
	}
	if err = serde.Register(domain.MatchPublished{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketSalesStarted{}); err != nil {
		return
	}
	if err = serde.Register(domain.MatchStatusUpdated{}); err != nil {
		return
	}
	if err = serde.Register(domain.SeatReserved{}); err != nil {
		return
	}
	if err = serde.Register(domain.SeatReleased{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketPurchased{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketCancelled{}); err != nil {
		return
	}
	if err = serde.Register(domain.MatchCancelled{}); err != nil {
		return
	}
	if err = serde.Register(domain.MatchPostponed{}); err != nil {
		return
	}
	if err = serde.Register(domain.AttendanceUpdated{}); err != nil {
		return
	}

	// Match snapshots
	if err = serde.RegisterKey(domain.MatchV1{}.SnapshotName(), domain.MatchV1{}); err != nil {
		return
	}

	// Ticket aggregate
	if err = serde.Register(domain.Ticket{}, func(v any) error {
		ticket := v.(*domain.Ticket)
		ticket.Aggregate = es.NewAggregate("", domain.TicketAggregate)
		return nil
	}); err != nil {
		return
	}

	// Ticket events
	if err = serde.Register(domain.TicketCreated{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketTransferred{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketValidated{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketUsed{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketCancelledDomain{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketRefunded{}); err != nil {
		return
	}
	if err = serde.Register(domain.TicketExpired{}); err != nil {
		return
	}

	// Ticket snapshots
	if err = serde.RegisterKey(domain.TicketV1{}.SnapshotName(), domain.TicketV1{}); err != nil {
		return
	}

	// Stadium aggregate
	if err = serde.Register(domain.Stadium{}, func(v any) error {
		stadium := v.(*domain.Stadium)
		stadium.Aggregate = es.NewAggregate("", domain.StadiumAggregate)
		return nil
	}); err != nil {
		return
	}

	// Stadium events
	if err = serde.Register(domain.StadiumCreated{}); err != nil {
		return
	}

	// Stadium snapshots
	if err = serde.RegisterKey(domain.StadiumV1{}.SnapshotName(), domain.StadiumV1{}); err != nil {
		return
	}

	// Season ticket aggregate
	if err = serde.Register(domain.SeasonTicket{}, func(v any) error {
		seasonTicket := v.(*domain.SeasonTicket)
		seasonTicket.Aggregate = es.NewAggregate("", domain.SeasonTicketAggregate)
		return nil
	}); err != nil {
		return
	}

	// Season ticket events
	if err = serde.Register(domain.SeasonTicketCreated{}); err != nil {
		return
	}
	if err = serde.Register(domain.SeasonTicketRenewed{}); err != nil {
		return
	}

	// Season ticket snapshots
	if err = serde.RegisterKey(domain.SeasonTicketV1{}.SnapshotName(), domain.SeasonTicketV1{}); err != nil {
		return
	}

	return
}

func startOutboxProcessor(ctx context.Context, outboxProcessor tm.OutboxProcessor, logger zerolog.Logger) {
	go func() {
		err := outboxProcessor.Start(ctx)
		if err != nil {
			logger.Error().Err(err).Msg("tickets outbox processor encountered an error")
		}
	}()
}