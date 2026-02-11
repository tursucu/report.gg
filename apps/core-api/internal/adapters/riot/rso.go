package riot

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/tursucu/report.gg/apps/core-api/graph/model"
)

type RiotAdapter struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	APIKey       string
	Redis        *redis.Client
	Limiter      *RiotRateLimiter
}

func NewRiotAdapter(rdb *redis.Client) *RiotAdapter {
	return &RiotAdapter{
		ClientID:     os.Getenv("RIOT_CLIENT_ID"),
		ClientSecret: os.Getenv("RIOT_CLIENT_SECRET"),
		RedirectURI:  os.Getenv("RIOT_REDIRECT_URI"),
		APIKey:       os.Getenv("RIOT_API_KEY"),
		Redis:        rdb,
		Limiter:      NewRiotRateLimiter(rdb),
	}
}

func GetCluster(region string) string {
	region = strings.ToLower(region)
	switch region {
	case "na1", "br1", "la1", "la2":
		return "americas"
	case "kr", "jp1":
		return "asia"
	case "euw1", "eun1", "tr1", "ru":
		return "europe"
	case "oc1", "ph2", "sg2", "th2", "tw2", "vn2":
		return "sea"
	default:
		return "europe" // Default fallback
	}
}

// ExchangeCode trades the Authorization Code for an Access Token
func (r *RiotAdapter) ExchangeCode(code string) (*TokenResponse, error) {
	tokenURL := "https://auth.riotgames.com/token"

	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", r.RedirectURI)

	req, err := http.NewRequest("POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	// Basic Auth (ClientID:ClientSecret)
	auth := base64.StdEncoding.EncodeToString([]byte(r.ClientID + ":" + r.ClientSecret))
	req.Header.Add("Authorization", "Basic "+auth)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("riot token error: %d - %s", resp.StatusCode, string(body))
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}

	return &tokenResp, nil
}

// GetUserAccount fetches the Riot Account (Puuid, GameName, TagLine) using Access Token
// Cluster: "europe" is standard for Account V1
func (r *RiotAdapter) GetUserAccount(accessToken string) (*RiotAccountResponse, error) {
	// Account API: GET /riot/account/v1/accounts/me
	apiURL := "https://europe.api.riotgames.com/riot/account/v1/accounts/me"

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("riot account error: %d - %s", resp.StatusCode, string(body))
	}

	var acc RiotAccountResponse
	if err := json.NewDecoder(resp.Body).Decode(&acc); err != nil {
		return nil, err
	}

	return &acc, nil
}

// GetSummoner fetches Summoner Profile (Icon, Level) by PUUID using API Key
func (r *RiotAdapter) GetSummoner(puuid string, region string) (*SummonerResponse, error) {
	// RATE LIMIT CHECK (App + Summoner-V4)
	if r.Limiter != nil {
		if err := r.Limiter.Wait(context.Background(), "summoner-v4"); err != nil {
			return nil, err
		}
	}

	// region e.g., "tr1"
	apiURL := fmt.Sprintf("https://%s.api.riotgames.com/lol/summoner/v4/summoners/by-puuid/%s", region, puuid)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("X-Riot-Token", r.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, nil // Not found in this region
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("riot summoner error: %d", resp.StatusCode)
	}

	var summoner SummonerResponse
	if err := json.NewDecoder(resp.Body).Decode(&summoner); err != nil {
		return nil, err
	}

	return &summoner, nil
}

// GetAccountByRiotID fetches Account info using API Key (Public Search)
func (r *RiotAdapter) GetAccountByRiotID(gameName, tagLine, region string) (*RiotAccountResponse, error) {
	// CACHE CHECK
	ctx := context.Background()
	cacheKey := fmt.Sprintf("riot:account:%s:%s", strings.ToLower(gameName), strings.ToLower(tagLine))

	if r.Redis != nil {
		val, err := r.Redis.Get(ctx, cacheKey).Result()
		if err == nil {
			var cachedAcc RiotAccountResponse
			json.Unmarshal([]byte(val), &cachedAcc)
			return &cachedAcc, nil
		}
	}

	// Dynamic Cluster
	cluster := GetCluster(region)

	apiURL := fmt.Sprintf("https://%s.api.riotgames.com/riot/account/v1/accounts/by-riot-id/%s/%s", cluster, gameName, tagLine)

	// RATE LIMIT CHECK (App + Account-V1)
	if r.Limiter != nil {
		if err := r.Limiter.Wait(context.Background(), "account-v1"); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("X-Riot-Token", r.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, nil // Not found
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("riot account by id error: %d", resp.StatusCode)
	}

	var acc RiotAccountResponse
	if err := json.NewDecoder(resp.Body).Decode(&acc); err != nil {
		return nil, err
	}

	// CACHE SET (TTL 24 Hours - Account PUUIDs rarely change)
	if r.Redis != nil {
		data, _ := json.Marshal(acc)
		r.Redis.Set(ctx, cacheKey, data, 24*time.Hour)
	}

	return &acc, nil
}

// --- MATCH-V5 ---

func (r *RiotAdapter) GetMatchIDs(puuid string, region string, start, count int, startTime int64) ([]string, error) {
	// RATE LIMIT (match-v5)
	if r.Limiter != nil {
		if err := r.Limiter.Wait(context.Background(), "match-v5"); err != nil {
			return nil, err
		}
	}

	cluster := GetCluster(region)
	apiURL := fmt.Sprintf("https://%s.api.riotgames.com/lol/match/v5/matches/by-puuid/%s/ids?start=%d&count=%d", cluster, puuid, start, count)

	if startTime > 0 {
		apiURL += fmt.Sprintf("&startTime=%d", startTime)
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("X-Riot-Token", r.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("riot match-ids error: %d", resp.StatusCode)
	}

	var matchIDs []string
	if err := json.NewDecoder(resp.Body).Decode(&matchIDs); err != nil {
		return nil, err
	}
	return matchIDs, nil
}

func (r *RiotAdapter) GetMatch(matchID string, region string) (*model.RiotMatchDTO, error) {
	// RATE LIMIT (match-v5)
	if r.Limiter != nil {
		if err := r.Limiter.Wait(context.Background(), "match-v5"); err != nil {
			return nil, err
		}
	}

	cluster := GetCluster(region)
	apiURL := fmt.Sprintf("https://%s.api.riotgames.com/lol/match/v5/matches/%s", cluster, matchID)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("X-Riot-Token", r.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("riot match error: %d", resp.StatusCode)
	}

	var matchData model.RiotMatchDTO
	if err := json.NewDecoder(resp.Body).Decode(&matchData); err != nil {
		return nil, err
	}
	return &matchData, nil
}

func (r *RiotAdapter) GetMatchTimeline(matchID string, region string) (*model.MatchTimelineDTO, error) {
	// RATE LIMIT (match-v5)
	if r.Limiter != nil {
		if err := r.Limiter.Wait(context.Background(), "match-v5"); err != nil {
			return nil, err
		}
	}

	cluster := GetCluster(region)
	apiURL := fmt.Sprintf("https://%s.api.riotgames.com/lol/match/v5/matches/%s/timeline", cluster, matchID)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("X-Riot-Token", r.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("riot match timeline error: %d", resp.StatusCode)
	}

	var timelineData model.MatchTimelineDTO
	if err := json.NewDecoder(resp.Body).Decode(&timelineData); err != nil {
		return nil, err
	}
	return &timelineData, nil
}

// --- LEAGUE-V4 ---

func (r *RiotAdapter) GetLeagueEntries(puuid string, region string) ([]interface{}, error) {
	// RATE LIMIT (league-v4)
	if r.Limiter != nil {
		if err := r.Limiter.Wait(context.Background(), "league-v4"); err != nil {
			return nil, err
		}
	}

	apiURL := fmt.Sprintf("https://%s.api.riotgames.com/lol/league/v4/entries/by-puuid/%s", region, puuid)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("X-Riot-Token", r.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("riot league error: %d", resp.StatusCode)
	}

	var specificLeagues []interface{} // use interface{} or define Rank struct
	if err := json.NewDecoder(resp.Body).Decode(&specificLeagues); err != nil {
		return nil, err
	}
	return specificLeagues, nil
}
