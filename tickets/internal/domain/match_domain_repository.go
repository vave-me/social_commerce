package domain

import "context"

// MatchDomainRepository is the repository interface for Match aggregate (write model)
type MatchDomainRepository interface {
	Load(ctx context.Context, id string) (*Match, error)
	Save(ctx context.Context, match *Match) error
}

// TicketDomainRepository is the repository interface for Ticket aggregate (write model)
type TicketDomainRepository interface {
	Load(ctx context.Context, id string) (*Ticket, error)
	Save(ctx context.Context, ticket *Ticket) error
}

// StadiumDomainRepository is the repository interface for Stadium aggregate (write model)
type StadiumDomainRepository interface {
	Load(ctx context.Context, id string) (*Stadium, error)
	Save(ctx context.Context, stadium *Stadium) error
}

// SeasonTicketDomainRepository is the repository interface for SeasonTicket aggregate (write model)
type SeasonTicketDomainRepository interface {
	Load(ctx context.Context, id string) (*SeasonTicket, error)
	Save(ctx context.Context, seasonTicket *SeasonTicket) error
}