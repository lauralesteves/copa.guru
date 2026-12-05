//go:generate mockgen -source=football_data_client.go -destination=football_data_client_mock.go -package=football_data

// Package football_data is the adapter for the football-data.org v4 API.
package football_data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.football-data.org"
	// WorldCupCode is the football-data.org competition code of the World Cup.
	WorldCupCode = "WC"

	authHeader  = "X-Auth-Token"
	dateLayout  = "2006-01-02"
	httpTimeout = 10 * time.Second
)

// FootballDataClient fetches World Cup matches from football-data.org.
// Every call goes through the client's rate limiter (10 requests per minute
// by default) and blocks until a request slot is free or ctx is done.
type FootballDataClient interface {
	// GetWorldCupMatches returns every match of the competition.
	GetWorldCupMatches(ctx context.Context) ([]*ExternalMatch, error)
	// GetMatchesByStatus returns the matches in any of the given external
	// statuses (e.g. ExternalStatusLive, ExternalStatusFinished).
	GetMatchesByStatus(ctx context.Context, statuses []string) ([]*ExternalMatch, error)
	// GetMatchesByDate returns the matches between dateFrom and dateTo
	// (inclusive, compared by UTC calendar day).
	GetMatchesByDate(ctx context.Context, dateFrom, dateTo time.Time) ([]*ExternalMatch, error)
}

// APIError is returned when the API answers with a non-200 status.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("football-data request failed (%d): %s", e.StatusCode, e.Body)
}

type client struct {
	apiKey      string
	baseURL     string
	competition string
	httpClient  *http.Client
	limiter     RateLimiter
}

// Option customizes the client built by NewClient.
type Option func(*client)

// WithBaseURL overrides the API base URL (used by tests).
func WithBaseURL(baseURL string) Option {
	return func(c *client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient overrides the HTTP client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *client) { c.httpClient = h }
}

// WithRateLimiter overrides the default 10 requests/minute limiter.
func WithRateLimiter(l RateLimiter) Option {
	return func(c *client) { c.limiter = l }
}

// NewClient builds a client authenticated with apiKey (see
// config.GetFootballDataAPIKey).
func NewClient(apiKey string, opts ...Option) FootballDataClient {
	c := &client{
		apiKey:      apiKey,
		baseURL:     DefaultBaseURL,
		competition: WorldCupCode,
		httpClient:  &http.Client{Timeout: httpTimeout},
		limiter:     NewRateLimiter(DefaultRateLimit, DefaultRateWindow, nil),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *client) GetWorldCupMatches(ctx context.Context) ([]*ExternalMatch, error) {
	return c.getMatches(ctx, nil)
}

func (c *client) GetMatchesByStatus(ctx context.Context, statuses []string) ([]*ExternalMatch, error) {
	if len(statuses) == 0 {
		return nil, fmt.Errorf("at least one status is required")
	}
	return c.getMatches(ctx, url.Values{"status": {strings.Join(statuses, ",")}})
}

func (c *client) GetMatchesByDate(ctx context.Context, dateFrom, dateTo time.Time) ([]*ExternalMatch, error) {
	if dateTo.Before(dateFrom) {
		return nil, fmt.Errorf("dateTo %s is before dateFrom %s", dateTo, dateFrom)
	}
	return c.getMatches(ctx, url.Values{
		"dateFrom": {dateFrom.UTC().Format(dateLayout)},
		"dateTo":   {dateTo.UTC().Format(dateLayout)},
	})
}

func (c *client) getMatches(ctx context.Context, query url.Values) ([]*ExternalMatch, error) {
	endpoint := fmt.Sprintf("%s/v4/competitions/%s/matches", c.baseURL, c.competition)
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}

	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limiter: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create matches request: %w", err)
	}
	req.Header.Set(authHeader, c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get matches: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var body MatchesResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("failed to decode matches response: %w", err)
	}
	return body.Matches, nil
}
