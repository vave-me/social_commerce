package grpc

import (
	"context"
	"database/sql"
	"google.golang.org/grpc"
	"middleman/internal/di"
	"middleman/tickets/internal/application"
	"middleman/tickets/internal/constants"
	"middleman/tickets/ticketspb"
)

type serverTx struct {
	c di.Container
	ticketspb.UnimplementedTicketsServiceServer
}

var _ ticketspb.TicketsServiceServer = (*serverTx)(nil)

func RegisterServerTx(container di.Container, registrar grpc.ServiceRegistrar) error {
	ticketspb.RegisterTicketsServiceServer(registrar, serverTx{
		c: container,
	})
	return nil
}

// Match Management Methods

func (s serverTx) CreateMatch(ctx context.Context, request *ticketspb.CreateMatchRequest) (resp *ticketspb.CreateMatchResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CreateMatch(ctx, request)
}

func (s serverTx) GetMatch(ctx context.Context, request *ticketspb.GetMatchRequest) (resp *ticketspb.GetMatchResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetMatch(ctx, request)
}

func (s serverTx) UpdateMatch(ctx context.Context, request *ticketspb.UpdateMatchRequest) (resp *ticketspb.UpdateMatchResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.UpdateMatch(ctx, request)
}

func (s serverTx) OpenMatchSales(ctx context.Context, request *ticketspb.OpenMatchSalesRequest) (resp *ticketspb.OpenMatchSalesResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.OpenMatchSales(ctx, request)
}

func (s serverTx) CloseMatchSales(ctx context.Context, request *ticketspb.CloseMatchSalesRequest) (resp *ticketspb.CloseMatchSalesResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CloseMatchSales(ctx, request)
}

func (s serverTx) CancelMatch(ctx context.Context, request *ticketspb.CancelMatchRequest) (resp *ticketspb.CancelMatchResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CancelMatch(ctx, request)
}

func (s serverTx) PostponeMatch(ctx context.Context, request *ticketspb.PostponeMatchRequest) (resp *ticketspb.PostponeMatchResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.PostponeMatch(ctx, request)
}

func (s serverTx) UpdateSectorPricing(ctx context.Context, request *ticketspb.UpdateSectorPricingRequest) (resp *ticketspb.UpdateSectorPricingResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.UpdateSectorPricing(ctx, request)
}

func (s serverTx) GetSectorAvailability(ctx context.Context, request *ticketspb.GetSectorAvailabilityRequest) (resp *ticketspb.GetSectorAvailabilityResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetSectorAvailability(ctx, request)
}

// Ticket Management Methods

func (s serverTx) PurchaseTickets(ctx context.Context, request *ticketspb.PurchaseTicketsRequest) (resp *ticketspb.PurchaseTicketsResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.PurchaseTickets(ctx, request)
}

func (s serverTx) ReserveTickets(ctx context.Context, request *ticketspb.ReserveTicketsRequest) (resp *ticketspb.ReserveTicketsResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.ReserveTickets(ctx, request)
}

func (s serverTx) GetTicket(ctx context.Context, request *ticketspb.GetTicketRequest) (resp *ticketspb.GetTicketResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetTicket(ctx, request)
}

func (s serverTx) TransferTicket(ctx context.Context, request *ticketspb.TransferTicketRequest) (resp *ticketspb.TransferTicketResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.TransferTicket(ctx, request)
}

func (s serverTx) ValidateTicket(ctx context.Context, request *ticketspb.ValidateTicketRequest) (resp *ticketspb.ValidateTicketResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.ValidateTicket(ctx, request)
}

func (s serverTx) CancelTicket(ctx context.Context, request *ticketspb.CancelTicketRequest) (resp *ticketspb.CancelTicketResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CancelTicket(ctx, request)
}

func (s serverTx) RefundTicket(ctx context.Context, request *ticketspb.RefundTicketRequest) (resp *ticketspb.RefundTicketResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.RefundTicket(ctx, request)
}

func (s serverTx) GetUserTickets(ctx context.Context, request *ticketspb.GetUserTicketsRequest) (resp *ticketspb.GetUserTicketsResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetUserTickets(ctx, request)
}

func (s serverTx) GetUserUpcomingMatches(ctx context.Context, request *ticketspb.GetUserUpcomingMatchesRequest) (resp *ticketspb.GetUserUpcomingMatchesResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetUserUpcomingMatches(ctx, request)
}

// Search Methods

func (s serverTx) GetUpcomingMatches(ctx context.Context, request *ticketspb.GetUpcomingMatchesRequest) (resp *ticketspb.GetUpcomingMatchesResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetUpcomingMatches(ctx, request)
}

func (s serverTx) SearchMatches(ctx context.Context, request *ticketspb.SearchMatchesRequest) (resp *ticketspb.SearchMatchesResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.SearchMatches(ctx, request)
}

// Season Ticket Methods

func (s serverTx) CreateSeasonTicket(ctx context.Context, request *ticketspb.CreateSeasonTicketRequest) (resp *ticketspb.CreateSeasonTicketResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CreateSeasonTicket(ctx, request)
}

func (s serverTx) RenewSeasonTicket(ctx context.Context, request *ticketspb.RenewSeasonTicketRequest) (resp *ticketspb.RenewSeasonTicketResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.RenewSeasonTicket(ctx, request)
}

// Stadium Methods

func (s serverTx) CreateStadium(ctx context.Context, request *ticketspb.CreateStadiumRequest) (resp *ticketspb.CreateStadiumResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CreateStadium(ctx, request)
}

func (s serverTx) GetStadium(ctx context.Context, request *ticketspb.GetStadiumRequest) (resp *ticketspb.GetStadiumResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetStadium(ctx, request)
}

// Transaction management
func (s serverTx) closeTx(tx *sql.Tx, err error) error {
	if p := recover(); p != nil {
		_ = tx.Rollback()
		panic(p)
	} else if err != nil {
		_ = tx.Rollback()
		return err
	} else {
		return tx.Commit()
	}
}