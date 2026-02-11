package riot

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	Scope        string `json:"scope"`
}

type RiotAccountResponse struct {
	Puuid    string `json:"puuid"`
	GameName string `json:"gameName"`
	TagLine  string `json:"tagLine"`
}

type SummonerResponse struct {
	Id            string `json:"id"`
	AccountId     string `json:"accountId"`
	Puuid         string `json:"puuid"`
	Name          string `json:"name"`
	ProfileIconId int    `json:"profileIconId"`
	RevisionDate  int64  `json:"revisionDate"`
	SummonerLevel int    `json:"summonerLevel"`
}

type MatchDto struct {
	Metadata MetadataDto `json:"metadata"`
	Info     InfoDto     `json:"info"`
}

type MetadataDto struct {
	DataVersion  string   `json:"dataVersion"`
	MatchId      string   `json:"matchId"`
	Participants []string `json:"participants"`
}

type InfoDto struct {
	GameCreation       int64            `json:"gameCreation"`
	GameDuration       int64            `json:"gameDuration"`
	GameEndTimestamp   int64            `json:"gameEndTimestamp"`
	GameId             int64            `json:"gameId"`
	GameMode           string           `json:"gameMode"`
	GameName           string           `json:"gameName"`
	GameStartTimestamp int64            `json:"gameStartTimestamp"`
	GameType           string           `json:"gameType"`
	GameVersion        string           `json:"gameVersion"`
	MapId              int              `json:"mapId"`
	Participants       []ParticipantDto `json:"participants"`
	PlatformId         string           `json:"platformId"`
	QueueId            int              `json:"queueId"`
	Teams              []TeamDto        `json:"teams"`
	TournamentCode     string           `json:"tournamentCode"`
}

type ParticipantDto struct {
	Assists                        int    `json:"assists"`
	Before15Minutes                int    `json:"-"` // Custom field for calculation if needed, otherwise ignore for now
	ChampionId                     int    `json:"championId"`
	ChampionName                   string `json:"championName"`
	Deaths                         int    `json:"deaths"`
	GoldEarned                     int    `json:"goldEarned"`
	GoldSpent                      int    `json:"goldSpent"`
	IndividualPosition             string `json:"individualPosition"`
	Kills                          int    `json:"kills"`
	Lane                           string `json:"lane"`
	Puuid                          string `json:"puuid"`
	RiotIdGameName                 string `json:"riotIdGameName"`
	RiotIdTagline                  string `json:"riotIdTagline"`
	Role                           string `json:"role"`
	SummonerName                   string `json:"summonerName"`
	TeamId                         int    `json:"teamId"`
	TotalDamageDealtToChampions    int    `json:"totalDamageDealtToChampions"`
	TotalMinionsKilled             int    `json:"totalMinionsKilled"`
	VisionScore                    int    `json:"visionScore"`
	Win                            bool   `json:"win"`
	PhysicalDamageDealtToChampions int    `json:"physicalDamageDealtToChampions"`
	MagicDamageDealtToChampions    int    `json:"magicDamageDealtToChampions"`
	TrueDamageDealtToChampions     int    `json:"trueDamageDealtToChampions"`
	DamageDealtToObjectives        int    `json:"damageDealtToObjectives"`
	DamageDealtToTurrets           int    `json:"damageDealtToTurrets"`
	TotalHeal                      int    `json:"totalHeal"`
	TimeCCingOthers                int    `json:"timeCCingOthers"`
	TotalTimeSpentDead             int    `json:"totalTimeSpentDead"`
}

type TeamDto struct {
	Bans       []BanDto      `json:"bans"`
	Objectives ObjectivesDto `json:"objectives"`
	TeamId     int           `json:"teamId"`
	Win        bool          `json:"win"`
}

type BanDto struct {
	ChampionId int `json:"championId"`
	PickTurn   int `json:"pickTurn"`
}

type ObjectivesDto struct {
	Baron      ObjectiveDto `json:"baron"`
	Champion   ObjectiveDto `json:"champion"`
	Dragon     ObjectiveDto `json:"dragon"`
	Inhibitor  ObjectiveDto `json:"inhibitor"`
	RiftHerald ObjectiveDto `json:"riftHerald"`
	Tower      ObjectiveDto `json:"tower"`
}

type ObjectiveDto struct {
	First bool `json:"first"`
	Kills int  `json:"kills"`
}
