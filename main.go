package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("retryget", flag.ContinueOnError)
	fs.SetOutput(stderr)
	attempts := fs.Int("attempts", DefaultAttempts, "total tries per url")
	timeout := fs.Duration("timeout", 10*time.Second, "per request timeout")
	maxDelay := fs.Duration("max-delay", DefaultMaxDelay, "cap for the backoff delay")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: retryget [flags] urls.txt")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}

	var input io.Reader = os.Stdin
	if path := fs.Arg(0); path != "-" {
		file, err := os.Open(path)
		if err != nil {
			fmt.Fprintf(stderr, "open %s: %v\n", path, err)
			return 2
		}
		defer file.Close()
		input = file
	}

	urls, err := readURLs(input)
	if err != nil {
		fmt.Fprintf(stderr, "read urls: %v\n", err)
		return 2
	}
	if len(urls) == 0 {
		fmt.Fprintln(stderr, ErrNoURLs)
		return 2
	}

	cfg := Config{
		Attempts: *attempts,
		MaxDelay: *maxDelay,
		Client:   &http.Client{Timeout: *timeout},
	}
	ctx := context.Background()
	outcomes := make([]Outcome, 0, len(urls))
	for _, url := range urls {
		outcomes = append(outcomes, Fetch(ctx, url, cfg))
	}

	summary := NewSummary(outcomes, time.Now())
	if err := WriteSummary(stdout, summary); err != nil {
		fmt.Fprintf(stderr, "write summary: %v\n", err)
		return 2
	}
	if summary.Failed > 0 {
		return 1
	}
	return 0
}

// readURLs returns the trimmed, non-comment lines of the input.
func readURLs(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	var urls []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}
