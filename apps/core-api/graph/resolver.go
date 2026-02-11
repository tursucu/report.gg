package graph

import (
	"github.com/tursucu/report.gg/apps/core-api/internal/adapters/riot"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/services"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	UserService     *services.UserService
	RiotAdapter     *riot.RiotAdapter
	SummonerService *services.SummonerService
}
