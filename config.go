package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// Endpoint is a single health check target from the ini file.
type Endpoint struct {
	Name    string
	URL     string
	Timeout time.Duration
}

// Config is the parsed endpoint list.
type Config struct {
	Endpoints []Endpoint
}

// LoadConfig reads an ini file with one section per endpoint. Comments start
// with # or ; and every section needs a url key.
func LoadConfig(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()

	var cfg Config
	current := Endpoint{}
	flush := func() {
		if current.Name == "" && current.URL == "" {
			return
		}
		cfg.Endpoints = append(cfg.Endpoints, current)
		current = Endpoint{}
	}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			flush()
			current.Name = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return Config{}, fmt.Errorf("line %q: expected key=value", line)
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "url":
			current.URL = strings.TrimSpace(value)
		case "timeout":
			d, err := time.ParseDuration(strings.TrimSpace(value))
			if err != nil {
				return Config{}, fmt.Errorf("endpoint %q: bad timeout: %w", current.Name, err)
			}
			current.Timeout = d
		default:
			return Config{}, fmt.Errorf("endpoint %q: unknown key %q", current.Name, strings.TrimSpace(key))
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, err
	}
	flush()

	if len(cfg.Endpoints) == 0 {
		return Config{}, fmt.Errorf("%s: no endpoints defined", path)
	}
	for _, ep := range cfg.Endpoints {
		if ep.URL == "" {
			return Config{}, fmt.Errorf("endpoint %q: url is required", ep.Name)
		}
	}
	return cfg, nil
}
