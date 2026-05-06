package application

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/application/commands"
	"middleman/tickets/internal/application/queries"
	"middleman/tickets/internal/domain"
	"time"
)

type (
	App interface {
		Commands
		Queries
	}

	Commands interface {
		// Match commands
		CreateMatch(ctx context.Context, cmd commands.CreateMatch) error
		UpdateMatch(ctx context.Context, cmd commands.UpdateMatch) error
		OpenMatchSales(ctx context.Context, cmd commands.OpenMatchSales) (int64, error)
		CloseMatchSales(ctx context.Context, cmd commands.CloseMatchSales) (*commands.CloseMatchSalesResult, error)
		CancelMatch(ctx context.Context, cmd commands.CancelMatch) (int32, error)
		PostponeMatch(ctx context.Context, cmd commands.PostponeMatch) error
		AddSector(ctx context.Context, cmd commands.AddSector) error
		InitializeSectorSeats(ctx context.Context, cmd commands.InitializeSectorSeats) error
		PublishMatch(ctx context.Context, cmd commands.PublishMatch) error
		UpdateSectorPricing(ctx context.Context, cmd commands.UpdateSectorPricing) (int64, int64, error)
		
		// Ticket commands
		PurchaseTicket(ctx context.Context, cmd commands.PurchaseTicket) error
		PurchaseTickets(ctx context.Context, cmd commands.PurchaseTickets) (*commands.PurchaseTicketsResult, error)
		ReserveTickets(ctx context.Context, cmd commands.ReserveTickets) (*commands.ReserveTicketsResult, error)
		TransferTicket(ctx context.Context, cmd commands.TransferTicket) (time.Time, error)
		ValidateTicket(ctx context.Context, cmd commands.ValidateTicket) (*commands.ValidateTicketResult, error)
		CancelTicket(ctx context.Context, cmd commands.CancelTicket) error
		RefundTicket(ctx context.Context, cmd commands.RefundTicket) (int64, string, error)
		
		// Season ticket commands
		CreateSeasonTicket(ctx context.Context, cmd commands.CreateSeasonTicket) error
		RenewSeasonTicket(ctx context.Context, cmd commands.RenewSeasonTicket) (*commands.RenewSeasonTicketResult, error)
		
		// Stadium commands
		CreateStadium(ctx context.Context, cmd commands.CreateStadium) error
	}

	Queries interface {
		// Match queries
		GetMatch(ctx context.Context, query queries.GetMatch) (*domain.Match, error)
		GetMatchCatalog(ctx context.Context, query queries.GetMatchCatalog) (*domain.MatchCatalog, error)
		GetSeatMap(ctx context.Context, query queries.GetSeatMap) (*domain.SectorSeatMap, error)
		SearchMatches(ctx context.Context, query queries.SearchMatches) ([]*domain.Match, int32, error)
		GetUpcomingMatches(ctx context.Context, query queries.GetUpcomingMatches) ([]*domain.Match, int32, error)
		GetSectorAvailability(ctx context.Context, query queries.GetSectorAvailability) (*queries.SectorAvailabilityResult, error)
		
		// Ticket queries
		GetTicket(ctx context.Context, query queries.GetTicket) (*domain.Ticket, *domain.Match, error)
		GetUserTickets(ctx context.Context, query queries.GetUserTickets) ([]*domain.TicketSummary, int32, error)
		GetUserUpcomingMatches(ctx context.Context, query queries.GetUserUpcomingMatches) ([]*domain.Match, error)
		
		// Stadium queries
		GetStadium(ctx context.Context, query queries.GetStadium) (*domain.Stadium, error)
	}

	Application struct {
		appCommands
		appQueries
	}

	appCommands struct {
		// Match command handlers
		commands.CreateMatchHandler
		commands.UpdateMatchHandler
		commands.OpenMatchSalesHandler
		commands.CloseMatchSalesHandler
		commands.CancelMatchHandler
		commands.PostponeMatchHandler
		commands.AddSectorHandler
		commands.InitializeSectorSeatsHandler
		commands.PublishMatchHandler
		commands.UpdateSectorPricingHandler
		
		// Ticket command handlers
		commands.PurchaseTicketHandler
		commands.PurchaseTicketsHandler
		commands.ReserveTicketsHandler
		commands.TransferTicketHandler
		commands.ValidateTicketHandler
		commands.CancelTicketHandler
		commands.RefundTicketHandler
		
		// Season ticket command handlers
		commands.CreateSeasonTicketHandler
		commands.RenewSeasonTicketHandler
		
		// Stadium command handlers
		commands.CreateStadiumHandler
	}

	appQueries struct {
		// Match query handlers
		queries.GetMatchHandler
		queries.GetMatchCatalogHandler
		queries.GetSeatMapHandler
		queries.SearchMatchesHandler
		queries.GetUpcomingMatchesHandler
		queries.GetSectorAvailabilityHandler
		
		// Ticket query handlers
		queries.GetTicketHandler
		queries.GetUserTicketsHandler
		queries.GetUserUpcomingMatchesHandler
		
		// Stadium query handlers
		queries.GetStadiumHandler
	}
)

var _ App = (*Application)(nil)

func New(
	matches domain.MatchDomainRepository,
	tickets domain.TicketDomainRepository,
	stadiums domain.StadiumDomainRepository,
	matchRepo domain.MatchRepository,
	ticketRepo domain.TicketRepository,
	matchCatalogRepo domain.MatchCatalogRepository,
	publisher ddd.EventPublisher[ddd.Event],
) *Application {
	return &Application{
		appCommands: appCommands{
			// Match commands
			CreateMatchHandler:           commands.NewCreateMatchHandler(matches, publisher),
			UpdateMatchHandler:           commands.NewUpdateMatchHandler(matches, publisher),
			OpenMatchSalesHandler:        commands.NewOpenMatchSalesHandler(matches, publisher),
			CloseMatchSalesHandler:       commands.NewCloseMatchSalesHandler(matches, publisher),
			CancelMatchHandler:           commands.NewCancelMatchHandler(matches, tickets, publisher),
			PostponeMatchHandler:         commands.NewPostponeMatchHandler(matches, publisher),
			AddSectorHandler:             commands.NewAddSectorHandler(matches, publisher),
			InitializeSectorSeatsHandler: commands.NewInitializeSectorSeatsHandler(matches, publisher),
			PublishMatchHandler:          commands.NewPublishMatchHandler(matches, publisher),
			UpdateSectorPricingHandler:   commands.NewUpdateSectorPricingHandler(matches, publisher),
			
			// Ticket commands
			PurchaseTicketHandler:  commands.NewPurchaseTicketHandler(matches, tickets, publisher),
			PurchaseTicketsHandler: commands.NewPurchaseTicketsHandler(matches, tickets, publisher),
			ReserveTicketsHandler:  commands.NewReserveTicketsHandler(matches, publisher),
			TransferTicketHandler:  commands.NewTransferTicketHandler(tickets, publisher),
			ValidateTicketHandler:  commands.NewValidateTicketHandler(tickets, publisher),
			CancelTicketHandler:    commands.NewCancelTicketHandler(tickets, matches, publisher),
			RefundTicketHandler:    commands.NewRefundTicketHandler(tickets, matches, publisher),
			
			// Season ticket commands
			CreateSeasonTicketHandler: commands.NewCreateSeasonTicketHandler(tickets, publisher),
			RenewSeasonTicketHandler:  commands.NewRenewSeasonTicketHandler(tickets, publisher),
			
			// Stadium commands
			CreateStadiumHandler: commands.NewCreateStadiumHandler(stadiums, publisher),
		},
		appQueries: appQueries{
			// Match queries
			GetMatchHandler:             queries.NewGetMatchHandler(matchRepo),
			GetMatchCatalogHandler:      queries.NewGetMatchCatalogHandler(matchCatalogRepo),
			GetSeatMapHandler:           queries.NewGetSeatMapHandler(matchCatalogRepo),
			SearchMatchesHandler:        queries.NewSearchMatchesHandler(matchRepo),
			GetUpcomingMatchesHandler:   queries.NewGetUpcomingMatchesHandler(matchRepo),
			GetSectorAvailabilityHandler: queries.NewGetSectorAvailabilityHandler(matchCatalogRepo),
			
			// Ticket queries
			GetTicketHandler:             queries.NewGetTicketHandler(ticketRepo, matchRepo),
			GetUserTicketsHandler:        queries.NewGetUserTicketsHandler(ticketRepo),
			GetUserUpcomingMatchesHandler: queries.NewGetUserUpcomingMatchesHandler(ticketRepo, matchRepo),
			
			// Stadium queries
			GetStadiumHandler: queries.NewGetStadiumHandler(matchRepo),
		},
	}
}