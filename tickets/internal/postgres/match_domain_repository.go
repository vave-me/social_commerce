package postgres

import (
	"context"
	"middleman/internal/es"
	"middleman/tickets/internal/domain"
)

// MatchDomainRepository implements domain.MatchDomainRepository
type MatchDomainRepository struct {
	es.AggregateRepository[*domain.Match]
}

var _ domain.MatchDomainRepository = (*MatchDomainRepository)(nil)

func NewMatchDomainRepository(repo es.AggregateRepository[*domain.Match]) *MatchDomainRepository {
	return &MatchDomainRepository{
		AggregateRepository: repo,
	}
}

func (r *MatchDomainRepository) Load(ctx context.Context, id string) (*domain.Match, error) {
	return r.AggregateRepository.Load(ctx, id)
}

func (r *MatchDomainRepository) Save(ctx context.Context, match *domain.Match) error {
	return r.AggregateRepository.Save(ctx, match)
}