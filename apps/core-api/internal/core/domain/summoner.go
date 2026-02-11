package domain

import "time"

type Summoner struct {
	Puuid         string     `bson:"puuid"`
	GameName      string     `bson:"gameName"`
	TagLine       string     `bson:"tagLine"`
	Region        string     `bson:"region"`
	ProfileIconId int        `bson:"profileIconId"`
	SummonerLevel int        `bson:"summonerLevel"`
	LastUpdated   *time.Time `bson:"lastUpdated"`

	Score               *float64             `bson:"score,omitempty"`
	RGGScore            *RGGScore            `bson:"rggScore,omitempty"`
	WinRate             *float64             `bson:"winRate,omitempty"`
	Matches             []*Match             `bson:"matches,omitempty"`
	PerformanceOverview *PerformanceOverview `bson:"performanceOverview,omitempty"`
}

type RGGScore struct {
	Score float64
	GPI   GPI
}

type GPI struct {
	Versatility   float64
	Consistency   float64
	Aggression    float64
	Vision        float64
	Fighting      float64
	Farming       float64
	Survivability float64
	Objectives    float64
}

type PerformanceOverview struct {
	Score                float64
	GoldDifferenceAt15   float64
	GoldShare            float64
	DamageShare          float64
	SoloDeaths           float64
	SoloKills            float64
	VisionScore          float64
	MainRole             string
	TotalMatchesAnalyzed int
}

type Match struct {
	Puuid        string `bson:"puuid"` // New for storage
	MatchId      string `bson:"matchId"`
	ChampionName string
	ChampionId   int
	Kills        int
	Deaths       int
	Assists      int
	Win          bool
	GameMode     string
	GameCreation float64
}
