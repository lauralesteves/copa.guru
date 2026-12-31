package football_data

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

// countingLimiter records calls and optionally fails.
type countingLimiter struct {
	calls atomic.Int32
	err   error
}

func (l *countingLimiter) Wait(ctx context.Context) error {
	l.calls.Add(1)
	return l.err
}

type capturedRequest struct {
	method string
	path   string
	query  url.Values
	token  string
}

func newTestServer(t *testing.T, status int, body []byte, captured *capturedRequest) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if captured != nil {
			*captured = capturedRequest{
				method: r.Method,
				path:   r.URL.Path,
				query:  r.URL.Query(),
				token:  r.Header.Get("X-Auth-Token"),
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newTestClient(srv *httptest.Server, limiter RateLimiter) FootballDataClient {
	return NewClient("test-key",
		WithBaseURL(srv.URL+"/"),
		WithHTTPClient(srv.Client()),
		WithRateLimiter(limiter),
	)
}

func TestGetWorldCupMatches_Success(t *testing.T) {
	var req capturedRequest
	srv := newTestServer(t, http.StatusOK, loadFixture(t, "matches_all.json"), &req)
	limiter := &countingLimiter{}

	matches, err := newTestClient(srv, limiter).GetWorldCupMatches(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 4 {
		t.Fatalf("len(matches) = %d, want 4", len(matches))
	}
	if req.method != http.MethodGet || req.path != "/v4/competitions/WC/matches" {
		t.Errorf("request = %s %s", req.method, req.path)
	}
	if len(req.query) != 0 {
		t.Errorf("query = %v, want empty", req.query)
	}
	if req.token != "test-key" {
		t.Errorf("X-Auth-Token = %q, want test-key", req.token)
	}
	if limiter.calls.Load() != 1 {
		t.Errorf("limiter calls = %d, want 1", limiter.calls.Load())
	}
}

func TestGetMatchesByStatus_Success(t *testing.T) {
	var req capturedRequest
	srv := newTestServer(t, http.StatusOK, loadFixture(t, "matches_live_finished.json"), &req)

	matches, err := newTestClient(srv, &countingLimiter{}).
		GetMatchesByStatus(context.Background(), []string{ExternalStatusLive, ExternalStatusFinished})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := req.query.Get("status"); got != "LIVE,FINISHED" {
		t.Errorf("status = %q, want LIVE,FINISHED", got)
	}
	if len(matches) != 2 || matches[1].Status != ExternalStatusInPlay {
		t.Errorf("unexpected matches: %+v", matches)
	}
}

func TestGetMatchesByStatus_RequiresStatus(t *testing.T) {
	limiter := &countingLimiter{}
	c := NewClient("k", WithBaseURL("http://unused"), WithRateLimiter(limiter))
	if _, err := c.GetMatchesByStatus(context.Background(), nil); err == nil {
		t.Fatal("expected error for empty statuses")
	}
	if limiter.calls.Load() != 0 {
		t.Error("limiter must not be consumed by invalid calls")
	}
}

func TestGetMatchesByDate_Success(t *testing.T) {
	var req capturedRequest
	srv := newTestServer(t, http.StatusOK, loadFixture(t, "matches_live_finished.json"), &req)

	// 23:30 in São Paulo is already the next day in UTC.
	sp := time.FixedZone("BRT", -3*60*60)
	from := time.Date(2026, 6, 10, 23, 30, 0, 0, sp)
	to := time.Date(2026, 6, 14, 12, 0, 0, 0, time.UTC)

	matches, err := newTestClient(srv, &countingLimiter{}).GetMatchesByDate(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := req.query.Get("dateFrom"); got != "2026-06-11" {
		t.Errorf("dateFrom = %q, want 2026-06-11", got)
	}
	if got := req.query.Get("dateTo"); got != "2026-06-14" {
		t.Errorf("dateTo = %q, want 2026-06-14", got)
	}
	if len(matches) != 2 {
		t.Errorf("len(matches) = %d, want 2", len(matches))
	}
}

func TestGetMatchesByDate_InvalidRange(t *testing.T) {
	c := NewClient("k", WithBaseURL("http://unused"), WithRateLimiter(&countingLimiter{}))
	from := time.Date(2026, 6, 14, 0, 0, 0, 0, time.UTC)
	if _, err := c.GetMatchesByDate(context.Background(), from, from.AddDate(0, 0, -1)); err == nil {
		t.Fatal("expected error for dateTo before dateFrom")
	}
}

func TestGetMatches_APIError(t *testing.T) {
	body := []byte(`{"message":"You reached your request limit.","errorCode":429}`)
	srv := newTestServer(t, http.StatusTooManyRequests, body, nil)

	_, err := newTestClient(srv, &countingLimiter{}).GetWorldCupMatches(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests || apiErr.Body != string(body) {
		t.Errorf("apiErr = %+v", apiErr)
	}
}

func TestGetMatches_InvalidJSON(t *testing.T) {
	srv := newTestServer(t, http.StatusOK, []byte(`{"matches": [`), nil)
	if _, err := newTestClient(srv, &countingLimiter{}).GetWorldCupMatches(context.Background()); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestGetMatches_LimiterErrorSkipsRequest(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(srv.Close)

	limiter := &countingLimiter{err: context.DeadlineExceeded}
	_, err := newTestClient(srv, limiter).GetWorldCupMatches(context.Background())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if hits.Load() != 0 {
		t.Errorf("server hits = %d, want 0", hits.Load())
	}
}

func TestGetMatches_RateLimitedAcrossCalls(t *testing.T) {
	srv := newTestServer(t, http.StatusOK, loadFixture(t, "matches_live_finished.json"), nil)
	clock := newFakeClock()
	c := newTestClient(srv, NewRateLimiter(DefaultRateLimit, DefaultRateWindow, clock))

	for i := 0; i < DefaultRateLimit+1; i++ {
		if _, err := c.GetWorldCupMatches(context.Background()); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if len(clock.sleeps) != 1 || clock.sleeps[0] != time.Minute {
		t.Errorf("sleeps = %v, want [1m]", clock.sleeps)
	}
}

func TestNewClient_Defaults(t *testing.T) {
	c, ok := NewClient("k").(*client)
	if !ok {
		t.Fatal("NewClient did not return *client")
	}
	if c.baseURL != DefaultBaseURL || c.competition != WorldCupCode || c.limiter == nil || c.httpClient == nil {
		t.Errorf("unexpected defaults: %+v", c)
	}
}
