package postgres

import (
	"context"
	"middleman/internal/es"
	"middleman/tickets/internal/domain"
)

// StadiumDomainRepository implements domain.StadiumDomainRepository
type StadiumDomainRepository struct {
	es.AggregateRepository[*domain.Stadium]
}

var _ domain.StadiumDomainRepository = (*StadiumDomainRepository)(nil)

func NewStadiumDomainRepository(repo es.AggregateRepository[*domain.Stadium]) *StadiumDomainRepository {
	return &StadiumDomainRepository{
		AggregateRepository: repo,
	}
}

func (r *StadiumDomainRepository) Load(ctx context.Context, id string) (*domain.Stadium, error) {
	return r.AggregateRepository.Load(ctx, id)
}

func (r *StadiumDomainRepository) Save(ctx context.Context, stadium *domain.Stadium) error {
	return r.AggregateRepository.Save(ctx, stadium)
}