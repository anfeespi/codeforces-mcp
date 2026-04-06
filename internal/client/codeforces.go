package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/anfeespi/codeforces-mcp/internal/types"
)

const (
	baseURL         = "https://codeforces.com/api"
	requestTimeout  = 15 * time.Second
	rateLimitDelay  = 2 * time.Second
)

// Client wraps the Codeforces API with rate limiting.
type Client struct {
	httpClient *http.Client
	mu         sync.Mutex
	lastReq    time.Time
}

// New creates a new Codeforces API client.
func New() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: requestTimeout},
	}
}

// rateLimit ensures at least 2 seconds between requests.
func (c *Client) rateLimit() {
	c.mu.Lock()
	defer c.mu.Unlock()
	since := time.Since(c.lastReq)
	if since < rateLimitDelay {
		time.Sleep(rateLimitDelay - since)
	}
	c.lastReq = time.Now()
}

// get performs a GET request and decodes the JSON response.
func (c *Client) get(endpoint string, params url.Values) (json.RawMessage, error) {
	c.rateLimit()

	u := fmt.Sprintf("%s/%s", baseURL, endpoint)
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	resp, err := c.httpClient.Get(u)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	var apiResp types.APIResponse[json.RawMessage]
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if apiResp.Status != "OK" {
		return nil, fmt.Errorf("API error: %s", apiResp.Comment)
	}

	return apiResp.Result, nil
}

// ContestList returns a list of contests.
func (c *Client) ContestList(gym bool) ([]types.Contest, error) {
	params := url.Values{}
	if gym {
		params.Set("gym", "true")
	} else {
		params.Set("gym", "false")
	}

	raw, err := c.get("contest.list", params)
	if err != nil {
		return nil, err
	}

	var contests []types.Contest
	if err := json.Unmarshal(raw, &contests); err != nil {
		return nil, fmt.Errorf("decoding contests: %w", err)
	}
	return contests, nil
}

// ContestRatingChanges returns rating changes after a contest.
func (c *Client) ContestRatingChanges(contestID int) ([]types.RatingChange, error) {
	params := url.Values{}
	params.Set("contestId", strconv.Itoa(contestID))

	raw, err := c.get("contest.ratingChanges", params)
	if err != nil {
		return nil, err
	}

	var changes []types.RatingChange
	if err := json.Unmarshal(raw, &changes); err != nil {
		return nil, fmt.Errorf("decoding rating changes: %w", err)
	}
	return changes, nil
}

// ContestStandings returns the standings of a contest.
func (c *Client) ContestStandings(contestID, from, count int, handles []string, showUnofficial bool) (*types.Standings, error) {
	params := url.Values{}
	params.Set("contestId", strconv.Itoa(contestID))
	if from > 0 {
		params.Set("from", strconv.Itoa(from))
	}
	if count > 0 {
		params.Set("count", strconv.Itoa(count))
	}
	if len(handles) > 0 {
		params.Set("handles", strings.Join(handles, ";"))
	}
	if showUnofficial {
		params.Set("showUnofficial", "true")
	}

	raw, err := c.get("contest.standings", params)
	if err != nil {
		return nil, err
	}

	var standings types.Standings
	if err := json.Unmarshal(raw, &standings); err != nil {
		return nil, fmt.Errorf("decoding standings: %w", err)
	}
	return &standings, nil
}

// ContestStatus returns submissions for a contest.
func (c *Client) ContestStatus(contestID int, handle string, from, count int) ([]types.Submission, error) {
	params := url.Values{}
	params.Set("contestId", strconv.Itoa(contestID))
	if handle != "" {
		params.Set("handle", handle)
	}
	if from > 0 {
		params.Set("from", strconv.Itoa(from))
	}
	if count > 0 {
		params.Set("count", strconv.Itoa(count))
	}

	raw, err := c.get("contest.status", params)
	if err != nil {
		return nil, err
	}

	var submissions []types.Submission
	if err := json.Unmarshal(raw, &submissions); err != nil {
		return nil, fmt.Errorf("decoding submissions: %w", err)
	}
	return submissions, nil
}

// UserInfo returns information about one or more users.
func (c *Client) UserInfo(handles []string) ([]types.User, error) {
	params := url.Values{}
	params.Set("handles", strings.Join(handles, ";"))

	raw, err := c.get("user.info", params)
	if err != nil {
		return nil, err
	}

	var users []types.User
	if err := json.Unmarshal(raw, &users); err != nil {
		return nil, fmt.Errorf("decoding users: %w", err)
	}
	return users, nil
}

// UserRating returns the rating history of a user.
func (c *Client) UserRating(handle string) ([]types.RatingChange, error) {
	params := url.Values{}
	params.Set("handle", handle)

	raw, err := c.get("user.rating", params)
	if err != nil {
		return nil, err
	}

	var changes []types.RatingChange
	if err := json.Unmarshal(raw, &changes); err != nil {
		return nil, fmt.Errorf("decoding rating history: %w", err)
	}
	return changes, nil
}

// UserStatus returns submissions of a user.
func (c *Client) UserStatus(handle string, from, count int) ([]types.Submission, error) {
	params := url.Values{}
	params.Set("handle", handle)
	if from > 0 {
		params.Set("from", strconv.Itoa(from))
	}
	if count > 0 {
		params.Set("count", strconv.Itoa(count))
	}

	raw, err := c.get("user.status", params)
	if err != nil {
		return nil, err
	}

	var submissions []types.Submission
	if err := json.Unmarshal(raw, &submissions); err != nil {
		return nil, fmt.Errorf("decoding submissions: %w", err)
	}
	return submissions, nil
}

// UserRatedList returns the list of rated users.
func (c *Client) UserRatedList(activeOnly bool) ([]types.User, error) {
	params := url.Values{}
	if activeOnly {
		params.Set("activeOnly", "true")
	}

	raw, err := c.get("user.ratedList", params)
	if err != nil {
		return nil, err
	}

	var users []types.User
	if err := json.Unmarshal(raw, &users); err != nil {
		return nil, fmt.Errorf("decoding rated users: %w", err)
	}
	return users, nil
}

// RecentActions returns recent actions on Codeforces.
func (c *Client) RecentActions(maxCount int) ([]types.RecentAction, error) {
	params := url.Values{}
	if maxCount > 0 {
		params.Set("maxCount", strconv.Itoa(maxCount))
	}

	raw, err := c.get("recentActions", params)
	if err != nil {
		return nil, err
	}

	var actions []types.RecentAction
	if err := json.Unmarshal(raw, &actions); err != nil {
		return nil, fmt.Errorf("decoding recent actions: %w", err)
	}
	return actions, nil
}
