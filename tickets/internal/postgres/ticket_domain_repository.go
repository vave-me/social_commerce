package postgres

import (
	"context"
	"middleman/internal/es"
	"middleman/tickets/internal/domain"
)

// TicketDomainRepository implements domain.TicketDomainRepository
type TicketDomainRepository struct {
	es.AggregateRepository[*domain.Ticket]
}

var _ domain.TicketDomainRepository = (*TicketDomainRepository)(nil)

func NewTicketDomainRepository(repo es.AggregateRepository[*domain.Ticket]) *TicketDomainRepository {
	return &TicketDomainRepository{
		AggregateRepository: repo,
	}
}

func (r *TicketDomainRepository) Load(ctx context.Context, id string) (*domain.Ticket, error) {
	return r.AggregateRepository.Load(ctx, id)
}

func (r *TicketDomainRepository) Save(ctx context.Context, ticket *domain.Ticket) error {
	return r.AggregateRepository.Save(ctx, ticket)
}