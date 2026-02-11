package ports

import (
	"context"

	"github.com/tursucu/report.gg/apps/core-api/internal/core/domain"
)

type MatchRepository interface {
	SaveBatch(ctx context.Context, matches []*domain.Match) error
	// GetMatchIDs returns a set of match IDs that already exist for the given list of IDs
	// This helps in filtering out matches we don't need to fetch/save again.
	GetExistingMatchIDs(ctx context.Context, matchIDs []string) (map[string]bool, error)
	GetMatchesByPuuid(ctx context.Context, puuid string, limit int, offset int) ([]*domain.Match, error)
}
