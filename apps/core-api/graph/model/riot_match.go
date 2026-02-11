package model

// RiotMatchDTO structs for parsing Match-V5 response
type RiotMatchDTO struct {
	Metadata Metadata `json:"metadata"`
	Info     Info     `json:"info"`
}

type Metadata struct {
	DataVersion  string   `json:"dataVersion"`
	MatchID      string   `json:"matchId"`
	Participants []string `json:"participants"`
}

type Info struct {
	GameCreation       int64         `json:"gameCreation"`
	GameDuration       int64         `json:"gameDuration"`
	GameEndTimestamp   int64         `json:"gameEndTimestamp"`
	GameId             int64         `json:"gameId"`
	GameMode           string        `json:"gameMode"`
	GameName           string        `json:"gameName"`
	GameStartTimestamp int64         `json:"gameStartTimestamp"`
	GameType           string        `json:"gameType"`
	GameVersion        string        `json:"gameVersion"`
	MapId              int           `json:"mapId"`
	Participants       []Participant `json:"participants"`
}

type Participant struct {
	Assists                     int        `json:"assists"`
	ChampionId                  int        `json:"championId"`
	ChampionName                string     `json:"championName"`
	Deaths                      int        `json:"deaths"`
	Kills                       int        `json:"kills"`
	Puuid                       string     `json:"puuid"`
	Win                         bool       `json:"win"`
	Role                        string     `json:"role"`
	TeamPosition                string     `json:"teamPosition"` // TOP, JUNGLE, MIDDLE, BOTTOM, UTILITY
	TeamId                      int        `json:"teamId"`       // 100 (Blue) or 200 (Red)
	TotalDamageDealtToChampions int        `json:"totalDamageDealtToChampions"`
	TotalMinionsKilled          int        `json:"totalMinionsKilled"`
	NeutralMinionsKilled        int        `json:"neutralMinionsKilled"`
	GoldEarned                  int        `json:"goldEarned"`
	VisionScore                 int        `json:"visionScore"`
	WardsPlaced                 int        `json:"wardsPlaced"`
	WardsKilled                 int        `json:"wardsKilled"`
	VisionWardsBoughtInGame     int        `json:"visionWardsBoughtInGame"`
	DamageDealtToObjectives     int        `json:"damageDealtToObjectives"`
	DamageDealtToTurrets        int        `json:"damageDealtToTurrets"`
	TimeCCingOthers             int        `json:"timeCCingOthers"`
	TotalHeal                   int        `json:"totalHeal"`
	TotalDamageTaken            int        `json:"totalDamageTaken"`
	Challenges                  Challenges `json:"challenges"`
	Perks                       Perks      `json:"perks"`
}

type Challenges struct {
	SoloKills                   int     `json:"soloKills"`
	KDA                         float64 `json:"kda"`
	GoldPerMinute               float64 `json:"goldPerMinute"`
	DamagePerMinute             float64 `json:"damagePerMinute"`
	TeamDamagePercentage        float64 `json:"teamDamagePercentage"`
	KillParticipation           float64 `json:"killParticipation"`
	VisionScorePerMinute        float64 `json:"visionScorePerMinute"`
	ControlWardsPlaced          int     `json:"controlWardsPlaced"`
	WardTakedowns               int     `json:"wardTakedowns"`
	EffectiveHealAndShielding   float64 `json:"effectiveHealAndShielding"`
	DamageTakenOnTeamPercentage float64 `json:"damageTakenOnTeamPercentage"`
}

type Perks struct {
	StatPerks StatPerks `json:"statPerks"`
	Styles    []Style   `json:"styles"`
}

type StatPerks struct {
	Defense int `json:"defense"`
	Flex    int `json:"flex"`
	Offense int `json:"offense"`
}

type Style struct {
	Description string      `json:"description"`
	Selections  []Selection `json:"selections"`
	Style       int         `json:"style"`
}

type Selection struct {
	Perk int `json:"perk"`
	Var1 int `json:"var1"`
	Var2 int `json:"var2"`
	Var3 int `json:"var3"`
}

// --- TIMELINE ---

type MatchTimelineDTO struct {
	Metadata Metadata     `json:"metadata"`
	Info     TimelineInfo `json:"info"`
}

type TimelineInfo struct {
	FrameInterval int     `json:"frameInterval"`
	Frames        []Frame `json:"frames"`
	GameId        int64   `json:"gameId"`
	Participants  []struct {
		ParticipantId int    `json:"participantId"`
		Puuid         string `json:"puuid"`
	} `json:"participants"`
}

type Frame struct {
	Events            []Event                     `json:"events"`
	ParticipantFrames map[string]ParticipantFrame `json:"participantFrames"` // Key is "1", "2", ... "10"
	Timestamp         int                         `json:"timestamp"`
}

type ParticipantFrame struct {
	ChampionStats            ChampionStats `json:"championStats"`
	CurrentGold              int           `json:"currentGold"`
	DamageStats              DamageStats   `json:"damageStats"`
	GoldPerSecond            int           `json:"goldPerSecond"`
	JungleMinionsKilled      int           `json:"jungleMinionsKilled"`
	Level                    int           `json:"level"`
	MinionsKilled            int           `json:"minionsKilled"`
	ParticipantId            int           `json:"participantId"`
	Position                 Position      `json:"position"`
	TimeEnemySpentControlled int           `json:"timeEnemySpentControlled"`
	TotalGold                int           `json:"totalGold"`
	Xp                       int           `json:"xp"`
}

type ChampionStats struct {
	AbilityHaste         int `json:"abilityHaste"`
	AbilityPower         int `json:"abilityPower"`
	Armor                int `json:"armor"`
	ArmorPen             int `json:"armorPen"`
	ArmorPenPercent      int `json:"armorPenPercent"`
	AttackDamage         int `json:"attackDamage"`
	AttackSpeed          int `json:"attackSpeed"`
	BonusArmorPenPercent int `json:"bonusArmorPenPercent"`
	BonusMagicPenPercent int `json:"bonusMagicPenPercent"`
	CcReduction          int `json:"ccReduction"`
	CooldownReduction    int `json:"cooldownReduction"`
	Health               int `json:"health"`
	HealthMax            int `json:"healthMax"`
	HealthRegen          int `json:"healthRegen"`
	Lifesteal            int `json:"lifesteal"`
	MagicPen             int `json:"magicPen"`
	MagicPenPercent      int `json:"magicPenPercent"`
	MagicResist          int `json:"magicResist"`
	MovementSpeed        int `json:"movementSpeed"`
	Omnivamp             int `json:"omnivamp"`
	PhysicalVamp         int `json:"physicalVamp"`
	Power                int `json:"power"`
	PowerMax             int `json:"powerMax"`
	PowerRegen           int `json:"powerRegen"`
	SpellVamp            int `json:"spellVamp"`
}

type DamageStats struct {
	MagicDamageDone               int `json:"magicDamageDone"`
	MagicDamageDoneToChampions    int `json:"magicDamageDoneToChampions"`
	MagicDamageTaken              int `json:"magicDamageTaken"`
	PhysicalDamageDone            int `json:"physicalDamageDone"`
	PhysicalDamageDoneToChampions int `json:"physicalDamageDoneToChampions"`
	PhysicalDamageTaken           int `json:"physicalDamageTaken"`
	TotalDamageDone               int `json:"totalDamageDone"`
	TotalDamageDoneToChampions    int `json:"totalDamageDoneToChampions"`
	TotalDamageTaken              int `json:"totalDamageTaken"`
	TrueDamageDone                int `json:"trueDamageDone"`
	TrueDamageDoneToChampions     int `json:"trueDamageDoneToChampions"`
	TrueDamageTaken               int `json:"trueDamageTaken"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Event struct {
	Timestamp int    `json:"timestamp"`
	Type      string `json:"type"` // e.g., CHAMPION_KILL, WARD_PLACED, ELITE_MONSTER_KILL
	// ... add other relevant event fields as needed
	KillerId                int   `json:"killerId"`
	VictimId                int   `json:"victimId"`
	AssistingParticipantIds []int `json:"assistingParticipantIds"`
}
