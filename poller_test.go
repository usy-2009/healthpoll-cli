package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeTemp(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "endpoints.ini")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoadConfigParsesSections(t *testing.T) {
	path := writeTemp(t, "# staging\n[api]\nurl = http://127.0.0.1:8080/healthz\ntimeout = 1500ms\n\n[edge]\nurl = http://127.0.0.1:9090/healthz\n")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cfg.Endpoints) != 2 {
		t.Fatalf("want 2 endpoints, got %d", len(cfg.Endpoints))
	}
	if cfg.Endpoints[0].Name != "api" || cfg.Endpoints[0].Timeout != 1500*time.Millisecond {
		t.Fatalf("unexpected first endpoint: %+v", cfg.Endpoints[0])
	}
	if cfg.Endpoints[1].Timeout != 0 {
		t.Fatalf("edge should inherit the default timeout, got %v", cfg.Endpoints[1].Timeout)
	}
}

func TestLoadConfigRejectsUnknownKey(t *testing.T) {
	path := writeTemp(t, "[api]\nurl = http://127.0.0.1/healthz\nretries = 3\n")
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected an error for unknown key")
	}
}

func TestPollAllReportsStatuses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/down" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	poller := NewPoller(time.Second)
	results := poller.PollAll(context.Background(), []Endpoint{
		{Name: "up", URL: srv.URL + "/up"},
		{Name: "down", URL: srv.URL + "/down"},
	})
	if len(results) != 2 {
		t.Fatalf("want 2 results, got %d", len(results))
	}
	if !results[0].Healthy() || results[0].Status != http.StatusOK {
		t.Fatalf("up endpoint not healthy: %+v", results[0])
	}
	if results[1].Healthy() {
		t.Fatalf("down endpoint reported healthy: %+v", results[1])
	}
	if got := Summarize(results); got.Healthy != 1 || got.Total != 2 {
		t.Fatalf("unexpected summary: %+v", got)
	}
}

func TestWriteTableMarksDownRows(t *testing.T) {
	var buf bytes.Buffer
	results := []Result{
		{Name: "api", Status: 200, Latency: 12 * time.Millisecond},
		{Name: "edge", Latency: 3 * time.Second, Err: context.DeadlineExceeded},
	}
	if err := WriteTable(&buf, results); err != nil {
		t.Fatalf("write table: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "ENDPOINT") || !strings.Contains(out, "api") {
		t.Fatalf("missing header or row: %q", out)
	}
	if !strings.Contains(out, "DOWN") || !strings.Contains(out, "deadline exceeded") {
		t.Fatalf("down row not rendered: %q", out)
	}
}
