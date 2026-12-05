package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunCountsStatusesAndCorsOn429(t *testing.T) {
	var n atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "https://copa.guru" || r.Header.Get("X-Test") != "1" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if n.Add(1) > 10 {
			w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := config{URL: srv.URL, Method: http.MethodGet, Requests: 30, Concurrency: 5, Origin: "https://copa.guru", Headers: []string{"X-Test: 1"}}
	res := run(context.Background(), srv.Client(), cfg)

	if res.Status[http.StatusOK] != 10 || res.Status[http.StatusTooManyRequests] != 20 {
		t.Fatalf("status counts = %v, want 10x200 and 20x429", res.Status)
	}
	if res.Completed != 30 || res.Cancelled != 0 {
		t.Fatalf("completed=%d cancelled=%d, want 30 and 0", res.Completed, res.Cancelled)
	}
	if res.Throttled429 != 20 || res.Throttled429C != 20 || res.Errors != 0 {
		t.Fatalf("429=%d with CORS=%d errors=%d", res.Throttled429, res.Throttled429C, res.Errors)
	}

	var out bytes.Buffer
	report(&out, cfg, res)
	for _, want := range []string{"429 Too Many Requests", "429 with Access-Control-Allow-Origin: 20 of 20"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report missing %q:\n%s", want, out.String())
		}
	}
}

func TestRunCountsTransportErrors(t *testing.T) {
	cfg := config{URL: "http://127.0.0.1:1", Method: http.MethodGet, Requests: 3, Concurrency: 2}
	res := run(context.Background(), http.DefaultClient, cfg)
	if res.Errors != 3 || res.FirstError == "" {
		t.Fatalf("errors = %d (%q), want 3", res.Errors, res.FirstError)
	}
}

func TestRunReportsCancelledRequestsOnTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	cfg := config{URL: srv.URL, Method: http.MethodGet, Requests: 50, Concurrency: 5}
	res := run(ctx, srv.Client(), cfg)

	if res.Completed != 0 || res.Errors != 0 || res.Cancelled != 50 {
		t.Fatalf("completed=%d errors=%d cancelled=%d, want 0/0/50", res.Completed, res.Errors, res.Cancelled)
	}
	var out bytes.Buffer
	report(&out, cfg, res)
	for _, want := range []string{"0 of 50 requests completed", "(0 req/s)", "cancelled by timeout     50"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report missing %q:\n%s", want, out.String())
		}
	}
}

func TestValidate(t *testing.T) {
	ok := config{URL: "https://example.com/health", Requests: 10, Concurrency: 2}
	if err := validate(ok); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	for name, cfg := range map[string]config{
		"no url":      {Requests: 1, Concurrency: 1},
		"bad scheme":  {URL: "example.com", Requests: 1, Concurrency: 1},
		"too many":    {URL: ok.URL, Requests: 5001, Concurrency: 1},
		"concurrency": {URL: ok.URL, Requests: 1, Concurrency: 0},
	} {
		if validate(cfg) == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
