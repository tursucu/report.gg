package riot

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) doRequest(method, url string) (*http.Response, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Riot-Token", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == 429 {
		// Simple retry logic or just return error for now
		return nil, fmt.Errorf("rate limited")
	}

	if resp.StatusCode != 200 {
		defer resp.Body.Close()
		return nil, fmt.Errorf("riot api error: status %d", resp.StatusCode)
	}

	return resp, nil
}

// Helper to get platform routing (e.g., tr1, euw1) from region
// In this app, we assume "region" passed from frontend IS the platform ID (e.g. TR1, EUW1)
// But for Account V1 and Match V5, we need "Regional Routing" (americas, europe, asia, sea)

func GetRegionalRouting(platformId string) string {
	platformId = strings.ToUpper(platformId)
	switch platformId {
	case "NA1", "BR1", "LA1", "LA2":
		return "americas"
	case "KR", "JP1":
		return "asia"
	case "EUW1", "EUNE1", "TR1", "RU":
		return "europe"
	case "OC1", "PH2", "SG2", "TH2", "TW2", "VN2":
		return "sea"
	default:
		return "europe" // Default fallback
	}
}

func (c *Client) GetAccountByRiotId(region, gameName, tagLine string) (*RiotAccountResponse, error) {
	routing := GetRegionalRouting(region)
	url := fmt.Sprintf("https://%s.api.riotgames.com/riot/account/v1/accounts/by-riot-id/%s/%s", routing, gameName, tagLine)

	resp, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var account RiotAccountResponse
	if err := json.NewDecoder(resp.Body).Decode(&account); err != nil {
		return nil, err
	}

	return &account, nil
}

func (c *Client) GetSummonerByPuuid(region, puuid string) (*SummonerResponse, error) {
	// For Summoner V4, we use the Platform ID (e.g., TR1) directly
	url := fmt.Sprintf("https://%s.api.riotgames.com/lol/summoner/v4/summoners/by-puuid/%s", strings.ToLower(region), puuid)

	resp, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var summoner SummonerResponse
	if err := json.NewDecoder(resp.Body).Decode(&summoner); err != nil {
		return nil, err
	}

	return &summoner, nil
}

func (c *Client) GetMatchIds(region, puuid string, start, count int) ([]string, error) {
	routing := GetRegionalRouting(region)
	url := fmt.Sprintf("https://%s.api.riotgames.com/lol/match/v5/matches/by-puuid/%s/ids?start=%d&count=%d", routing, puuid, start, count)

	resp, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var matchIds []string
	if err := json.NewDecoder(resp.Body).Decode(&matchIds); err != nil {
		return nil, err
	}

	return matchIds, nil
}

func (c *Client) GetMatch(region, matchId string) (*MatchDto, error) {
	routing := GetRegionalRouting(region)
	url := fmt.Sprintf("https://%s.api.riotgames.com/lol/match/v5/matches/%s", routing, matchId)

	resp, err := c.doRequest("GET", url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var match MatchDto
	if err := json.NewDecoder(resp.Body).Decode(&match); err != nil {
		return nil, err
	}

	return &match, nil
}
