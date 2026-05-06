package postgres

import (
	"context"
	"middleman/internal/es"
	"middleman/tickets/internal/domain"
)

// SeasonTicketDomainRepository implements domain.SeasonTicketDomainRepository
type SeasonTicketDomainRepository struct {
	es.AggregateRepository[*domain.SeasonTicket]
}

var _ domain.SeasonTicketDomainRepository = (*SeasonTicketDomainRepository)(nil)

func NewSeasonTicketDomainRepository(repo es.AggregateRepository[*domain.SeasonTicket]) *SeasonTicketDomainRepository {
	return &SeasonTicketDomainRepository{
		AggregateRepository: repo,
	}
}

func (r *SeasonTicketDomainRepository) Load(ctx context.Context, id string) (*domain.SeasonTicket, error) {
	return r.AggregateRepository.Load(ctx, id)
}

func (r *SeasonTicketDomainRepository) Save(ctx context.Context, seasonTicket *domain.SeasonTicket) error {
	return r.AggregateRepository.Save(ctx, seasonTicket)
}