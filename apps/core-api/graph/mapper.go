package graph

import (
	"github.com/tursucu/report.gg/apps/core-api/graph/model"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/domain"
)

func MapUser(u *domain.User) *model.User {
	riotAccounts := make([]*model.RiotAccount, len(u.RiotAccounts))
	for i, acc := range u.RiotAccounts {
		riotAccounts[i] = &model.RiotAccount{
			Puuid:         acc.Puuid,
			GameName:      acc.GameName,
			TagLine:       acc.TagLine,
			Region:        acc.Region,
			ProfileIconID: acc.ProfileIconID,
			SummonerLevel: acc.SummonerLevel,
		}
	}

	return &model.User{
		ID:             u.ID.String(),
		Email:          u.Email,
		ProfilePicture: &u.ProfilePicture,
		RiotAccounts:   riotAccounts,
		CreatedAt:      u.CreatedAt.String(),
	}
}
