package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"text/tabwriter"
	"time"
)

// Result captures a single probe of one endpoint.
type Result struct {
	Name      string
	URL       string
	Status    int
	Latency   time.Duration
	Err       error
	CheckedAt time.Time
}

// Healthy reports whether the probe returned a 2xx or 3xx status.
func (r Result) Healthy() bool {
	return r.Err == nil && r.Status >= 200 && r.Status < 400
}

// Poller issues HTTP probes against a fixed set of endpoints.
type Poller struct {
	client    *http.Client
	defaultTO time.Duration
}

// NewPoller builds a poller that reuses connections across rounds.
func NewPoller(defaultTimeout time.Duration) *Poller {
	return &Poller{
		client:    &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 4}},
		defaultTO: defaultTimeout,
	}
}

// PollAll probes every endpoint concurrently and keeps the input order.
func (p *Poller) PollAll(ctx context.Context, endpoints []Endpoint) []Result {
	results := make([]Result, len(endpoints))
	var wg sync.WaitGroup
	for i := range endpoints {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = p.poll(ctx, endpoints[i])
		}(i)
	}
	wg.Wait()
	return results
}

func (p *Poller) poll(ctx context.Context, ep Endpoint) Result {
	timeout := ep.Timeout
	if timeout <= 0 {
		timeout = p.defaultTO
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, ep.URL, nil)
	if err != nil {
		return Result{Name: ep.Name, URL: ep.URL, Err: err, CheckedAt: start}
	}
	req.Header.Set("User-Agent", "healthpoll/1.0")

	resp, err := p.client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return Result{Name: ep.Name, URL: ep.URL, Latency: latency, Err: err, CheckedAt: start}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	return Result{Name: ep.Name, URL: ep.URL, Status: resp.StatusCode, Latency: latency, CheckedAt: start}
}

// Summary aggregates one poll round.
type Summary struct {
	Total   int
	Healthy int
}

// Summarize counts how many results came back healthy.
func Summarize(results []Result) Summary {
	s := Summary{Total: len(results)}
	for _, r := range results {
		if r.Healthy() {
			s.Healthy++
		}
	}
	return s
}

// WriteTable renders results as a fixed-width status table.
func WriteTable(w io.Writer, results []Result) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "ENDPOINT\tSTATUS\tLATENCY\tDETAIL"); err != nil {
		return err
	}
	for _, r := range results {
		status := "DOWN"
		if r.Healthy() {
			status = "UP"
		}
		detail := "-"
		switch {
		case r.Err != nil:
			detail = shorten(r.Err.Error(), 56)
		case r.Status != 0:
			detail = fmt.Sprintf("http %d", r.Status)
		}
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.Name, status, r.Latency.Round(time.Millisecond), detail); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func shorten(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit-3] + "..."
}
