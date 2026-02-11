package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents a registered user in the system.
type User struct {
	ID             uuid.UUID       `bson:"_id" json:"id"`
	Email          string          `bson:"email" json:"email"`
	PasswordHash   string          `bson:"passwordHash,omitempty" json:"-"` // Empty if social login only
	ProfilePicture string          `bson:"profilePicture" json:"profilePicture"`
	SocialAccounts []SocialAccount `bson:"socialAccounts" json:"socialAccounts"`
	RiotAccounts   []RiotAccount   `bson:"riotAccounts" json:"riotAccounts"`
	CreatedAt      time.Time       `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time       `bson:"updatedAt" json:"updatedAt"`
}

// SocialAccount represents a linked OAuth provider (Google, Discord, etc.)
type SocialAccount struct {
	Provider   string `bson:"provider" json:"provider"`     // google, discord, facebook, apple
	ProviderID string `bson:"providerId" json:"providerId"` // The unique ID from the provider
	Email      string `bson:"email" json:"email"`           // Email associated with that social account
}

// RiotAccount represents a verified Riot Games account linked to the user.
type RiotAccount struct {
	Puuid         string    `bson:"puuid" json:"puuid"`
	GameName      string    `bson:"gameName" json:"gameName"`
	TagLine       string    `bson:"tagLine" json:"tagLine"`
	Region        string    `bson:"region" json:"region"`
	ProfileIconID int       `bson:"profileIconId" json:"profileIconId"`
	SummonerLevel int       `bson:"summonerLevel" json:"summonerLevel"`
	LinkedAt      time.Time `bson:"linkedAt" json:"linkedAt"`
}

func NewUser(email string) *User {
	return &User{
		ID:             uuid.New(),
		Email:          email,
		SocialAccounts: []SocialAccount{},
		RiotAccounts:   []RiotAccount{},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
}
