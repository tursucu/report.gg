package riot

import "github.com/go-redis/redis_rate/v10"

// RateLimitConfig holds the limits for App and Services
type RateLimitConfig struct {
	AppLimits     []redis_rate.Limit
	ServiceLimits map[string][]redis_rate.Limit
}

// Global Config matching the user's JSON
var RiotLimits = RateLimitConfig{
	// "app_rate_limits": ["500 requests every 10 seconds", "30000 requests every 10 minutes"]
	AppLimits: []redis_rate.Limit{
		redis_rate.PerSecond(50),   // 500/10s = 50/s
		redis_rate.PerMinute(3000), // 30000/10m = 3000/m
	},
	ServiceLimits: map[string][]redis_rate.Limit{
		// "summoner-v4": ["1600 requests every 1 minutes"] (by-puuid)
		"summoner-v4": {
			redis_rate.PerMinute(1600),
		},
		// "match-v5": ["2000 requests every 10 seconds"...] (matches/by-puuid)
		"match-v5": {
			redis_rate.PerSecond(200), // 2000/10s = 200/s
		},
		// "account-v1": ["1000 requests every 1 minutes"...]
		"account-v1": {
			redis_rate.PerMinute(1000),
		},
		// "league-v4": (Mixed, taking the tightest restriction for safety)
		// Entries: 50/10s = 5/s
		"league-v4": {
			redis_rate.PerSecond(5),
		},
	},
}
