package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	code, err := run(os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthpoll:", err)
	}
	os.Exit(code)
}

func run(args []string, out io.Writer) (int, error) {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	fs.SetOutput(out)
	interval := fs.Duration("interval", 5*time.Second, "delay between poll rounds")
	timeout := fs.Duration("timeout", 2*time.Second, "per-request timeout when an endpoint sets none")
	once := fs.Bool("once", false, "run one round and exit")
	if err := fs.Parse(args); err != nil {
		return 2, err
	}
	if fs.NArg() != 1 {
		return 2, fmt.Errorf("expected one endpoints file, got %d arguments", fs.NArg())
	}
	if *interval < time.Second {
		return 2, fmt.Errorf("interval must be at least 1s")
	}
	cfg, err := LoadConfig(fs.Arg(0))
	if err != nil {
		return 2, err
	}

	poller := NewPoller(*timeout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	exit := 0
	for {
		started := time.Now()
		results := poller.PollAll(ctx, cfg.Endpoints)
		fmt.Fprintf(out, "round %s\n", started.Format(time.RFC3339))
		if err := WriteTable(out, results); err != nil {
			return 1, err
		}
		sum := Summarize(results)
		fmt.Fprintf(out, "%d/%d healthy\n\n", sum.Healthy, sum.Total)
		if sum.Healthy < sum.Total {
			exit = 1
		}
		if *once {
			return exit, nil
		}
		select {
		case <-ctx.Done():
			return exit, nil
		case <-time.After(*interval):
		}
	}
}
