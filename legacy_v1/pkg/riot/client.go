package riot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

type Client struct {
	apiKey     string
	region     string
	httpClient *http.Client
	redis      *redis.Client
	// Local rate limiters (Token Bucket)
	shortLimit *rate.Limiter
	longLimit  *rate.Limiter
}

func NewClient(apiKey, region, redisAddr string) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	return &Client{
		apiKey:     apiKey,
		region:     region,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		redis:      rdb,
		// 20 requests burst, replenish 20 every second (Approximation for 500/10s)
		// Better approach is to use a distributed rate limiter, but for MVP local + redis check is okay
		shortLimit: rate.NewLimiter(rate.Every(10*time.Second/500), 20),
		longLimit:  rate.NewLimiter(rate.Every(600*time.Second/30000), 100),
	}
}

func (c *Client) GetSummonerByName(name string) (map[string]interface{}, error) {
	return c.request(fmt.Sprintf("/lol/summoner/v4/summoners/by-name/%s", name))
}

func (c *Client) GetAccountByRiotId(gameName, tagLine string) (map[string]interface{}, error) {
	// Account V1 is usually on 'europe', 'americas', etc.
	routing := c.getRoutingRegion()
	url := fmt.Sprintf("https://%s.api.riotgames.com/riot/account/v1/accounts/by-riot-id/%s/%s", routing, gameName, tagLine)
	return c.doRequest(url)
}

func (c *Client) GetSummonerByPuuid(puuid string) (map[string]interface{}, error) {
	return c.request(fmt.Sprintf("/lol/summoner/v4/summoners/by-puuid/%s", puuid))
}

// Match V5
func (c *Client) GetMatchIdsByPuuid(puuid string, start, count int) ([]string, error) {
	routing := c.getRoutingRegion()
	url := fmt.Sprintf("https://%s.api.riotgames.com/lol/match/v5/matches/by-puuid/%s/ids?start=%d&count=%d", routing, puuid, start, count)

	body, err := c.doRequestRaw(url)
	if err != nil {
		return nil, err
	}

	var matches []string
	err = json.Unmarshal(body, &matches)
	return matches, err
}

func (c *Client) GetMatch(matchId string) (map[string]interface{}, error) {
	routing := c.getRoutingRegion()
	url := fmt.Sprintf("https://%s.api.riotgames.com/lol/match/v5/matches/%s", routing, matchId)
	return c.doRequest(url)
}

func (c *Client) request(endpoint string) (map[string]interface{}, error) {
	url := fmt.Sprintf("https://%s.api.riotgames.com%s", c.region, endpoint)
	return c.doRequest(url)
}

// Refactored to use doRequestRaw
func (c *Client) doRequest(url string) (map[string]interface{}, error) {
	body, err := c.doRequestRaw(url)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	err = json.Unmarshal(body, &result)
	return result, err
}

func (c *Client) doRequestRaw(url string) ([]byte, error) {
	// 1. Wait for Rate Limits
	ctx := context.Background()
	if err := c.shortLimit.Wait(ctx); err != nil {
		return nil, err
	}
	if err := c.longLimit.Wait(ctx); err != nil {
		return nil, err
	}

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("X-Riot-Token", c.apiKey)

	fmt.Printf("[RiotClient] Requesting %s\n", url)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Riot API Error: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func (c *Client) getRoutingRegion() string {
	switch c.region {
	case "euw1", "eun1", "tr1", "ru":
		return "europe"
	case "na1", "la1", "la2", "br1":
		return "americas"
	case "kr", "jp1":
		return "asia"
	default:
		return "europe"
	}
}
