// Command load-check fires N requests with C concurrent workers at one URL
// and reports how many responses came back with each status code. It is meant
// to confirm, after a deploy, that API Gateway throttling answers 429 above
// the configured limit and that the 429 carries CORS headers.
//
//	go run ./scripts/load-check -url https://<api-id>.execute-api.us-east-1.amazonaws.com/Prod/health -n 600 -c 100
//
// Every request is billed and counts against the stage limits shared with real
// users: prefer a cheap public route (GET /health) and a quiet moment.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type headerFlags []string

func (h *headerFlags) String() string     { return strings.Join(*h, ", ") }
func (h *headerFlags) Set(v string) error { *h = append(*h, v); return nil }

type config struct {
	URL         string
	Method      string
	Requests    int
	Concurrency int
	Origin      string
	Headers     []string
	Body        string
}

type result struct {
	Status        map[int]int
	Sent          int // requests handed to a worker
	Completed     int // requests that got a response or a transport error
	Cancelled     int // requests not sent because the timeout expired
	Errors        int
	FirstError    string
	Throttled429  int
	Throttled429C int // 429s with Access-Control-Allow-Origin
	Duration      time.Duration
}

func run(ctx context.Context, client *http.Client, cfg config) result {
	res := result{Status: map[int]int{}}
	var mu sync.Mutex
	jobs := make(chan struct{})
	var wg sync.WaitGroup

	start := time.Now()
	for w := 0; w < cfg.Concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				status, cors, err := do(ctx, client, cfg)
				mu.Lock()
				if err != nil && ctx.Err() != nil {
					// Aborted by the timeout: not a server or network failure.
					res.Cancelled++
					mu.Unlock()
					continue
				}
				res.Completed++
				if err != nil {
					res.Errors++
					if res.FirstError == "" {
						res.FirstError = err.Error()
					}
				} else {
					res.Status[status]++
					if status == http.StatusTooManyRequests {
						res.Throttled429++
						if cors {
							res.Throttled429C++
						}
					}
				}
				mu.Unlock()
			}
		}()
	}
	sent := 0
send:
	for sent < cfg.Requests {
		select {
		case jobs <- struct{}{}:
			sent++
		case <-ctx.Done():
			break send
		}
	}
	close(jobs)
	wg.Wait()
	res.Duration = time.Since(start)
	res.Sent = sent
	res.Cancelled += cfg.Requests - sent
	return res
}

func do(ctx context.Context, client *http.Client, cfg config) (int, bool, error) {
	var body io.Reader
	if cfg.Body != "" {
		body = strings.NewReader(cfg.Body)
	}
	req, err := http.NewRequestWithContext(ctx, cfg.Method, cfg.URL, body)
	if err != nil {
		return 0, false, err
	}
	if cfg.Body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cfg.Origin != "" {
		req.Header.Set("Origin", cfg.Origin)
	}
	for _, h := range cfg.Headers {
		k, v, ok := strings.Cut(h, ":")
		if !ok {
			return 0, false, fmt.Errorf("invalid header %q, want Name: value", h)
		}
		req.Header.Set(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, false, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, resp.Header.Get("Access-Control-Allow-Origin") != "", nil
}

func report(w io.Writer, cfg config, res result) {
	rate := 0.0
	if secs := res.Duration.Seconds(); secs > 0 {
		rate = float64(res.Completed) / secs
	}
	fmt.Fprintf(w, "%s %s: %d of %d requests completed, concurrency %d, %s (%.0f req/s)\n",
		cfg.Method, cfg.URL, res.Completed, cfg.Requests, cfg.Concurrency,
		res.Duration.Round(time.Millisecond), rate)
	codes := make([]int, 0, len(res.Status))
	for c := range res.Status {
		codes = append(codes, c)
	}
	sort.Ints(codes)
	for _, c := range codes {
		fmt.Fprintf(w, "  %d %-22s %d\n", c, http.StatusText(c), res.Status[c])
	}
	if res.Errors > 0 {
		fmt.Fprintf(w, "  transport errors         %d (first: %s)\n", res.Errors, res.FirstError)
	}
	if res.Cancelled > 0 {
		fmt.Fprintf(w, "  cancelled by timeout     %d\n", res.Cancelled)
	}
	if res.Throttled429 > 0 && cfg.Origin != "" {
		fmt.Fprintf(w, "429 with Access-Control-Allow-Origin: %d of %d\n", res.Throttled429C, res.Throttled429)
	}
}

func main() {
	var cfg config
	var headers headerFlags
	flag.StringVar(&cfg.URL, "url", "", "full URL to call (required)")
	flag.StringVar(&cfg.Method, "method", http.MethodGet, "HTTP method")
	flag.IntVar(&cfg.Requests, "n", 300, "total number of requests")
	flag.IntVar(&cfg.Concurrency, "c", 50, "concurrent workers")
	flag.StringVar(&cfg.Origin, "origin", "https://copa.guru", "Origin header (empty to omit)")
	flag.StringVar(&cfg.Body, "body", "", "request body (sent as application/json)")
	flag.Var(&headers, "H", "extra header \"Name: value\" (repeatable)")
	timeout := flag.Duration("timeout", 2*time.Minute, "overall timeout")
	flag.Parse()
	cfg.Headers = headers
	cfg.Method = strings.ToUpper(cfg.Method)

	if err := validate(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "load-check:", err)
		flag.Usage()
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{MaxIdleConnsPerHost: cfg.Concurrency},
	}
	res := run(ctx, client, cfg)
	report(os.Stdout, cfg, res)
	if res.Completed == 0 || res.Errors == res.Completed {
		os.Exit(1)
	}
}

func validate(cfg config) error {
	switch {
	case cfg.URL == "":
		return errors.New("-url is required")
	case !strings.HasPrefix(cfg.URL, "http://") && !strings.HasPrefix(cfg.URL, "https://"):
		return errors.New("-url must start with http:// or https://")
	case cfg.Requests < 1 || cfg.Requests > 5000:
		return errors.New("-n must be between 1 and 5000")
	case cfg.Concurrency < 1 || cfg.Concurrency > 500:
		return errors.New("-c must be between 1 and 500")
	}
	return nil
}
