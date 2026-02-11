package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/domain"
)

// UserRepository definitions.
type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindBySocialID(ctx context.Context, provider, providerID string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
}

type SummonerRepository interface {
	Save(ctx context.Context, summoner *domain.Summoner) error
	FindByPuuid(ctx context.Context, puuid string) (*domain.Summoner, error)
	FindByRiotID(ctx context.Context, name, tag string) (*domain.Summoner, error)
	Search(ctx context.Context, query string) ([]*domain.Summoner, error)
}
